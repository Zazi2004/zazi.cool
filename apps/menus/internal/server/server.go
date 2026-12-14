// Package server holds the HTTP handlers of the menus app: a JSON API under /api/
// and the embedded front, which handles every other URL on the client side.
package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"zazi.cool/menus/internal/images"
	"zazi.cool/menus/internal/ratelimit"
	"zazi.cool/menus/internal/recipe"
)

// readyTimeout bounds the database check of /readyz so a stuck database cannot hang probes.
const readyTimeout = 2 * time.Second

// Store is what the handlers need from the persistence layer. *store.Store satisfies
// it, and tests pass a fake.
type Store interface {
	Ping(ctx context.Context) error

	ListIngredients(ctx context.Context) ([]recipe.Ingredient, error)
	CreateIngredient(ctx context.Context, name string, pantry bool) (recipe.Ingredient, error)
	UpdateIngredient(ctx context.Context, id int64, p recipe.IngredientPatch) (recipe.Ingredient, error)
	DeleteIngredient(ctx context.Context, id int64) error

	ListRecipes(ctx context.Context) ([]recipe.Summary, error)
	GetRecipe(ctx context.Context, id int64) (recipe.Recipe, error)
	CreateRecipe(ctx context.Context, in recipe.Input) (recipe.Recipe, error)
	UpdateRecipe(ctx context.Context, id int64, in recipe.Input) (recipe.Recipe, error)
	DeleteRecipe(ctx context.Context, id int64) error

	Selection(ctx context.Context) (recipe.Selection, error)
	SelectRecipe(ctx context.Context, recipeID int64, servings *int) error
	UnselectRecipe(ctx context.Context, recipeID int64) error
	SetChoice(ctx context.Context, ingredientID int64, checked bool) error
	AddExtra(ctx context.Context, label string) error
	DeleteExtra(ctx context.Context, id int64) error
	ClearSelection(ctx context.Context) error
	CreatePhoto(ctx context.Context, p images.Photo) (int64, error)
	GetPhoto(ctx context.Context, id int64, size images.Size) ([]byte, error)
}

// Authenticator checks the password and handles sessions. *auth.Manager satisfies it.
type Authenticator interface {
	Login(ctx context.Context, w http.ResponseWriter, password string) error
	Logout(ctx context.Context, w http.ResponseWriter, r *http.Request) error
	Authenticated(r *http.Request) (bool, error)
}

// Config gathers the dependencies and settings of the handlers.
type Config struct {
	Store Store
	Auth  Authenticator
	// Static holds the built front (index.html and assets).
	Static fs.FS
	// Version is the git SHA of the running build, served by /version.
	Version string
	// BaseURL is the public URL without trailing slash: unsafe requests from another
	// Origin are refused, and HSTS is sent when it starts with https://.
	BaseURL string
	// TrustProxy makes the client IP come from X-Forwarded-For (behind Traefik).
	TrustProxy bool
	// LoginLimit is the number of login attempts allowed per IP and per hour.
	LoginLimit int
	// WriteLimit is the number of write requests (any /api/ method but GET, login
	// excepted) allowed per IP and per minute.
	WriteLimit int
	// ShortcutName is the Apple Shortcut that receives the shopping list.
	ShortcutName string
}

type handler struct {
	cfg Config
	// photoSlot is a semaphore of one place: a photo is processed only while holding
	// it (see createPhoto).
	photoSlot chan struct{}
}

// NewHandler returns the HTTP handler of the application.
func NewHandler(cfg Config) http.Handler {
	h := &handler{cfg: cfg, photoSlot: make(chan struct{}, 1)}
	loginLimiter := ratelimit.New(cfg.LoginLimit, time.Hour)
	writeLimiter := ratelimit.New(cfg.WriteLimit, time.Minute)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", h.readyz)
	mux.HandleFunc("GET /version", h.version)

	mux.Handle("POST /api/login", h.rateLimited(loginLimiter, h.login))
	mux.HandleFunc("POST /api/logout", h.logout)
	mux.Handle("GET /api/session", h.requireSession(http.HandlerFunc(h.session)))

	mux.Handle("GET /api/ingredients", h.requireSession(http.HandlerFunc(h.listIngredients)))
	mux.Handle("POST /api/ingredients", h.requireSession(http.HandlerFunc(h.createIngredient)))
	mux.Handle("PATCH /api/ingredients/{id}", h.requireSession(http.HandlerFunc(h.updateIngredient)))
	mux.Handle("DELETE /api/ingredients/{id}", h.requireSession(http.HandlerFunc(h.deleteIngredient)))
	mux.Handle("GET /api/recipes", h.requireSession(http.HandlerFunc(h.listRecipes)))
	mux.Handle("POST /api/recipes", h.requireSession(http.HandlerFunc(h.createRecipe)))
	mux.Handle("GET /api/recipes/{id}", h.requireSession(http.HandlerFunc(h.getRecipe)))
	mux.Handle("PUT /api/recipes/{id}", h.requireSession(http.HandlerFunc(h.updateRecipe)))
	mux.Handle("DELETE /api/recipes/{id}", h.requireSession(http.HandlerFunc(h.deleteRecipe)))
	mux.Handle("GET /api/shopping", h.requireSession(http.HandlerFunc(h.getShoppingList)))
	mux.Handle("DELETE /api/shopping", h.requireSession(http.HandlerFunc(h.clearSelection)))
	mux.Handle("PUT /api/shopping/recipes/{id}", h.requireSession(http.HandlerFunc(h.selectRecipe)))
	mux.Handle("DELETE /api/shopping/recipes/{id}", h.requireSession(http.HandlerFunc(h.unselectRecipe)))
	mux.Handle("PUT /api/shopping/items/{id}", h.requireSession(http.HandlerFunc(h.setChoice)))
	mux.Handle("POST /api/shopping/extras", h.requireSession(http.HandlerFunc(h.addExtra)))
	mux.Handle("DELETE /api/shopping/extras/{id}", h.requireSession(http.HandlerFunc(h.deleteExtra)))
	mux.Handle("POST /api/photos", h.requireSession(http.HandlerFunc(h.createPhoto)))
	mux.Handle("GET /api/photos/{id}", h.requireSession(http.HandlerFunc(h.getPhoto)))
	// Any other /api/ URL answers JSON, never the front: 401 without a session (so an
	// unknown URL does not reveal which routes exist), 404 with one.
	mux.Handle("/api/", h.requireSession(http.HandlerFunc(apiNotFound)))

	mux.Handle("/", staticHandler(cfg.Static))

	return h.securityHeaders(h.sameOrigin(h.limitWrites(writeLimiter, h.jsonOnly(mux))))
}

// healthz is the liveness probe: the process answers, nothing else is checked.
func healthz(w http.ResponseWriter, _ *http.Request) {
	writeText(w, http.StatusOK, "ok")
}

// readyz is the readiness probe: it succeeds only when the database answers.
func (h *handler) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()
	if err := h.cfg.Store.Ping(ctx); err != nil {
		slog.Error("readiness check failed", "error", err)
		writeText(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeText(w, http.StatusOK, "ok")
}

func (h *handler) version(w http.ResponseWriter, _ *http.Request) {
	writeText(w, http.StatusOK, h.cfg.Version)
}

func writeText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write([]byte(body + "\n")); err != nil {
		slog.Warn("write response", "error", err)
	}
}

// writeJSON writes v as the JSON body of the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("write response", "error", err)
	}
}

type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// writeError answers with the error format of the spec (§7): a stable code for the
// front and a French message to show.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: code, Message: message})
}

func apiNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "Ressource introuvable.")
}

func (h *handler) internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeError(w, http.StatusInternalServerError, "internal", "Erreur interne, réessayez plus tard.")
}

func isHTTPS(baseURL string) bool {
	return strings.HasPrefix(baseURL, "https://")
}
