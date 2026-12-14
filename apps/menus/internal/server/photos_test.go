package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"zazi.cool/menus/internal/images"
	"zazi.cool/menus/internal/images/imagestest"
	"zazi.cool/menus/internal/recipe"
)

// fakePhotos keeps the photos in memory. The mutex makes it safe for the concurrent
// uploads of TestPhotosAreProcessedOneAtATime.
type fakePhotos struct {
	mu     sync.Mutex
	photos map[int64]images.Photo
}

func newFakePhotos() *fakePhotos { return &fakePhotos{photos: map[int64]images.Photo{}} }

func (f *fakePhotos) CreatePhoto(_ context.Context, p images.Photo) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := int64(len(f.photos) + 1)
	f.photos[id] = p
	return id, nil
}

func (f *fakePhotos) GetPhoto(_ context.Context, id int64, size images.Size) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.photos[id]
	if !ok {
		return nil, recipe.ErrNotFound
	}
	if size == images.SizeFull {
		return p.Full, nil
	}
	return p.Card, nil
}

func (f *fakePhotos) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.photos)
}

func photosHandler() http.Handler {
	cfg := testConfig()
	cfg.Store = fakeStore{fakePhotos: newFakePhotos()}
	return NewHandler(cfg)
}

// multipartBody puts data in the "file" part of a multipart/form-data body, after a
// text field, as a browser's FormData would.
func multipartBody(t *testing.T, field string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if err := mw.WriteField("note", "ignored"); err != nil {
		t.Fatal(err)
	}
	fw, err := mw.CreateFormFile(field, "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, mw.FormDataContentType()
}

// uploadPhoto sends data as the photo of POST /api/photos, with a session.
func uploadPhoto(t *testing.T, h http.Handler, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := multipartBody(t, "file", data)
	req := httptest.NewRequest(http.MethodPost, "/api/photos", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, withSession(req))
	return rec
}

// uploaded uploads data, expects 201 and returns the id of the photo.
func uploaded(t *testing.T, h http.Handler, data []byte) int64 {
	t.Helper()
	rec := uploadPhoto(t, h, data)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload = %d %s, want 201", rec.Code, rec.Body.String())
	}
	var p photoJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.ID < 1 {
		t.Fatalf("upload answer %q: %v", rec.Body.String(), err)
	}
	return p.ID
}

// servedPhoto GETs one size of a photo, expects a JPEG and decodes it.
func servedPhoto(t *testing.T, h http.Handler, id int64, size string) ([]byte, image.Image) {
	t.Helper()
	rec := apiRequest(h, http.MethodGet, fmt.Sprintf("/api/photos/%d?size=%s", id, size), "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("GET %s = %d %s %s", size, rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	img, format, err := image.Decode(bytes.NewReader(rec.Body.Bytes()))
	if err != nil || format != "jpeg" {
		t.Fatalf("%s is not a JPEG: %v %s", size, err, format)
	}
	return rec.Body.Bytes(), img
}

func dims(img image.Image) [2]int { return [2]int{img.Bounds().Dx(), img.Bounds().Dy()} }

// CA4: a 4000 x 3000 JPEG with an EXIF GPS position is served at 1600 px (photo) and
// 480 px (card), with no EXIF data; a file of 11 MB answers 413, a GIF 415.
func TestCA4PhotoUpload(t *testing.T) {
	h := photosHandler()
	id := uploaded(t, h, imagestest.WithGPSExif(t, imagestest.JPEG(t, imagestest.Gradient(4000, 3000))))

	for size, want := range map[string][2]int{"full": {1600, 1200}, "card": {480, 480}} {
		data, img := servedPhoto(t, h, id, size)
		if got := dims(img); got != want {
			t.Errorf("%s = %v, want %v", size, got, want)
		}
		// No APP1 marker (FF E1) and no "Exif" signature anywhere in the file.
		if bytes.Contains(data, []byte{0xFF, 0xE1}) || bytes.Contains(data, []byte("Exif")) {
			t.Errorf("%s still carries EXIF data", size)
		}
	}

	if rec := uploadPhoto(t, h, make([]byte, 11<<20)); rec.Code != http.StatusRequestEntityTooLarge || errorCode(t, rec) != "too_large" {
		t.Errorf("11 MB = %d %s, want 413 too_large", rec.Code, rec.Body.String())
	}

	var g bytes.Buffer
	if err := gif.Encode(&g, imagestest.Filled(20, 15, color.White), nil); err != nil {
		t.Fatal(err)
	}
	if rec := uploadPhoto(t, h, g.Bytes()); rec.Code != http.StatusUnsupportedMediaType || errorCode(t, rec) != "unsupported_format" {
		t.Errorf("GIF = %d %s, want 415 unsupported_format", rec.Code, rec.Body.String())
	}
}

// CA4b (API): a 1000 x 1000 image gives a 1000 x 750 photo cropped at the centre; a
// 1600 x 1190 image, within the 1 % tolerance, is not cropped.
func TestCA4bPhotoCrop(t *testing.T) {
	h := photosHandler()

	// Blue, with a red band over the 125 top rows that the centred crop removes.
	img := imagestest.Filled(1000, 1000, color.RGBA{0, 0, 255, 255})
	for y := range 125 {
		for x := range 1000 {
			img.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	_, full := servedPhoto(t, h, uploaded(t, h, imagestest.PNG(t, img)), "full")
	if got := dims(full); got != [2]int{1000, 750} {
		t.Errorf("1000x1000 = %v, want 1000x750", got)
	}
	if r, _, b, _ := full.At(500, 0).RGBA(); r>>8 > 20 || b>>8 < 230 {
		t.Errorf("top pixel = %v, want blue: the top of the image is not cropped", full.At(500, 0))
	}

	_, kept := servedPhoto(t, h, uploaded(t, h, imagestest.JPEG(t, imagestest.Gradient(1600, 1190))), "full")
	if got := dims(kept); got != [2]int{1600, 1190} {
		t.Errorf("1600x1190 = %v, want it kept whole", got)
	}
}

func TestPhotoUploadErrors(t *testing.T) {
	valid := imagestest.JPEG(t, imagestest.Gradient(40, 30))
	tests := []struct {
		name     string
		data     []byte
		wantCode int
		wantErr  string
	}{
		{"4001 px", imagestest.PNG(t, imagestest.Filled(4001, 10, color.White)), http.StatusUnprocessableEntity, "invalid_photo"},
		{"unreadable", []byte("pas une image"), http.StatusUnprocessableEntity, "invalid_photo"},
		{"truncated JPEG", valid[:len(valid)/2], http.StatusUnprocessableEntity, "invalid_photo"},
		{"WebP", append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 32)...), http.StatusUnsupportedMediaType, "unsupported_format"},
	}
	h := photosHandler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := uploadPhoto(t, h, tt.data)
			if rec.Code != tt.wantCode || errorCode(t, rec) != tt.wantErr {
				t.Errorf("= %d %s, want %d %s", rec.Code, rec.Body.String(), tt.wantCode, tt.wantErr)
			}
		})
	}

	t.Run("no file part", func(t *testing.T) {
		body, contentType := multipartBody(t, "image", valid)
		req := httptest.NewRequest(http.MethodPost, "/api/photos", body)
		req.Header.Set("Content-Type", contentType)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, withSession(req))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("= %d %s, want 400", rec.Code, rec.Body.String())
		}
	})
	t.Run("JSON body", func(t *testing.T) {
		if rec := apiRequest(h, http.MethodPost, "/api/photos", `{}`); rec.Code != http.StatusBadRequest {
			t.Errorf("= %d %s, want 400", rec.Code, rec.Body.String())
		}
	})
	t.Run("multipart elsewhere", func(t *testing.T) {
		body, contentType := multipartBody(t, "file", valid)
		req := httptest.NewRequest(http.MethodPost, "/api/ingredients", body)
		req.Header.Set("Content-Type", contentType)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, withSession(req))
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Errorf("= %d, want 415: only the photo upload takes multipart", rec.Code)
		}
	})
}

// A transparent PNG is accepted and served as a JPEG.
func TestPNGIsServedAsJPEG(t *testing.T) {
	h := photosHandler()
	id := uploaded(t, h, imagestest.PNG(t, imagestest.Filled(400, 300, color.NRGBA{0, 0, 0, 0})))
	_, img := servedPhoto(t, h, id, "full") // fails unless image/jpeg
	if r, g, b, _ := img.At(10, 10).RGBA(); r>>8 < 245 || g>>8 < 245 || b>>8 < 245 {
		t.Errorf("transparent pixel = %v, want white", img.At(10, 10))
	}
}

func TestGetPhoto(t *testing.T) {
	h := photosHandler()
	id := uploaded(t, h, imagestest.JPEG(t, imagestest.Gradient(400, 300)))
	path := fmt.Sprintf("/api/photos/%d", id)

	rec := apiRequest(h, http.MethodGet, path+"?size=card", "")
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", got)
	}
	if rec.Header().Get("Content-Length") != fmt.Sprint(rec.Body.Len()) {
		t.Errorf("Content-Length = %s for %d bytes", rec.Header().Get("Content-Length"), rec.Body.Len())
	}

	for _, tt := range []struct {
		path     string
		wantCode int
		wantErr  string
	}{
		{path + "?size=foo", http.StatusUnprocessableEntity, "invalid_size"},
		{path, http.StatusUnprocessableEntity, "invalid_size"},
		{path + "?size=FULL", http.StatusUnprocessableEntity, "invalid_size"},
		{"/api/photos/99?size=full", http.StatusNotFound, "not_found"},
		{"/api/photos/abc?size=full", http.StatusNotFound, "not_found"},
	} {
		rec := apiRequest(h, http.MethodGet, tt.path, "")
		if rec.Code != tt.wantCode || errorCode(t, rec) != tt.wantErr {
			t.Errorf("GET %s = %d %s, want %d %s", tt.path, rec.Code, rec.Body.String(), tt.wantCode, tt.wantErr)
		}
		// An error must not be cached for a year.
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s: Cache-Control = %q, want no-store", tt.path, got)
		}
	}
}

func TestPhotoRoutesNeedSession(t *testing.T) {
	h := photosHandler()
	body, contentType := multipartBody(t, "file", imagestest.JPEG(t, imagestest.Gradient(40, 30)))
	req := httptest.NewRequest(http.MethodPost, "/api/photos", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("POST without session = %d, want 401", rec.Code)
	}
	if rec := send(h, http.MethodGet, "/api/photos/1?size=full", "", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET without session = %d, want 401", rec.Code)
	}
}

// The write limit of T1 counts the photo uploads too.
func TestPhotoUploadsAreRateLimited(t *testing.T) {
	cfg := testConfig()
	cfg.Store = fakeStore{fakePhotos: newFakePhotos()}
	cfg.WriteLimit = 1
	h := NewHandler(cfg)
	data := imagestest.JPEG(t, imagestest.Gradient(40, 30))
	if rec := uploadPhoto(t, h, data); rec.Code != http.StatusCreated {
		t.Fatalf("first = %d, want 201", rec.Code)
	}
	if rec := uploadPhoto(t, h, data); rec.Code != http.StatusTooManyRequests {
		t.Errorf("second = %d, want 429", rec.Code)
	}
}

// NF9: while a photo is being processed, a second upload waits for its turn, and one
// whose client gives up while waiting stops there.
func TestPhotosAreProcessedOneAtATime(t *testing.T) {
	photos := newFakePhotos()
	cfg := testConfig()
	cfg.Store = fakeStore{fakePhotos: photos}
	h := &handler{cfg: cfg, photoSlot: make(chan struct{}, 1)}
	data := imagestest.JPEG(t, imagestest.Gradient(40, 30))

	newRequest := func(ctx context.Context) *http.Request {
		body, contentType := multipartBody(t, "file", data)
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/photos", body)
		req.Header.Set("Content-Type", contentType)
		return req
	}

	h.photoSlot <- struct{}{} // another photo is being processed
	done := make(chan int)
	go func() {
		rec := httptest.NewRecorder()
		h.createPhoto(rec, newRequest(context.Background()))
		done <- rec.Code
	}()
	select {
	case code := <-done:
		t.Fatalf("upload finished (%d) while the slot was taken", code)
	case <-time.After(100 * time.Millisecond):
	}

	// A client that gives up while waiting: its upload is dropped, not stored.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h.createPhoto(httptest.NewRecorder(), newRequest(ctx))
	if n := photos.count(); n != 0 {
		t.Errorf("%d photos stored while the slot was taken, want 0", n)
	}

	<-h.photoSlot // the other photo is done: the waiting upload goes on
	if code := <-done; code != http.StatusCreated {
		t.Errorf("waiting upload = %d, want 201", code)
	}
	if n := photos.count(); n != 1 {
		t.Errorf("%d photos stored, want 1", n)
	}
}

// CA5 (API, real store): a recipe saved with an uploaded photo shows it; replacing it
// makes the old one unknown (404), and so does deleting the recipe. A photoId that
// names no photo is a validation error.
func TestCA5RecipePhotoThroughAPI(t *testing.T) {
	h, _ := dbHandler(t)
	photo := func() int64 { return uploaded(t, h, imagestest.JPEG(t, imagestest.Gradient(400, 300))) }
	status := func(id int64) int {
		return apiRequest(h, http.MethodGet, fmt.Sprintf("/api/photos/%d?size=card", id), "").Code
	}
	first, second := photo(), photo()

	in := recipeInputJSON{Title: "Tarte aux pommes", Servings: 6, PhotoID: &first}
	rec := apiRequest(h, http.MethodPost, "/api/recipes", mustJSON(t, in))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rec.Code, rec.Body.String())
	}
	created := decodeRecipe(t, rec.Body.Bytes())
	if created.PhotoID == nil || *created.PhotoID != first {
		t.Fatalf("photoId = %v, want %d", created.PhotoID, first)
	}
	if list := apiRequest(h, http.MethodGet, "/api/recipes", "").Body.String(); !strings.Contains(list, fmt.Sprintf(`"photoId":%d`, first)) {
		t.Errorf("list = %s, want photoId %d", list, first)
	}

	path := fmt.Sprintf("/api/recipes/%d", created.ID)
	in.PhotoID = &second
	if rec := apiRequest(h, http.MethodPut, path, mustJSON(t, in)); rec.Code != http.StatusOK {
		t.Fatalf("put = %d %s", rec.Code, rec.Body.String())
	}
	if status(first) != http.StatusNotFound || status(second) != http.StatusOK {
		t.Errorf("after replace: first %d, second %d; want 404 200", status(first), status(second))
	}

	if rec := apiRequest(h, http.MethodDelete, path, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d", rec.Code)
	}
	if status(second) != http.StatusNotFound {
		t.Errorf("photo of the deleted recipe = %d, want 404", status(second))
	}

	in.PhotoID = &second // purged with its recipe
	rec = apiRequest(h, http.MethodPost, "/api/recipes", mustJSON(t, in))
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "invalid_recipe" ||
		!strings.Contains(rec.Body.String(), "Cette photo n'existe pas.") {
		t.Errorf("unknown photo = %d %s, want 422 invalid_recipe", rec.Code, rec.Body.String())
	}
}
