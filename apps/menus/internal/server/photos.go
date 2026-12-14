package server

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"zazi.cool/menus/internal/images"
	"zazi.cool/menus/internal/recipe"
)

const (
	// maxPhotoBytes bounds the uploaded file (NF3): 10 MB. The body may be a little
	// larger: multipartOverhead leaves room for the boundaries and part headers.
	maxPhotoBytes     = 10 << 20
	multipartOverhead = 64 << 10

	// photoCacheControl: a photo never changes under its id (a new photo gets a new
	// id), so the browser may keep it for a year without asking again (NF3).
	photoCacheControl = "private, max-age=31536000, immutable"
)

const (
	msgPhotoTooHeavy  = "Photo trop lourde : 10 Mo au plus."
	msgPhotoFormat    = "Format non pris en charge : JPEG ou PNG uniquement."
	msgPhotoTooLarge  = "Photo trop grande : 4 000 pixels de côté au plus."
	msgPhotoInvalid   = "Cette image est illisible."
	msgPhotoNoFile    = "Envoi multipart/form-data attendu, avec la photo dans le champ « file »."
	msgPhotoBadUpload = "Envoi interrompu ou invalide."
	msgPhotoSize      = "Taille de photo inconnue : card ou full."
)

// photoJSON is the answer of POST /api/photos: the id to put in RecipeInput.photoId.
type photoJSON struct {
	ID int64 `json:"id"`
}

// createPhoto receives a JPEG or PNG in the "file" part of a multipart body, makes its
// two JPEG sizes and stores them, attached to no recipe yet.
func (h *handler) createPhoto(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes+multipartOverhead)
	data, ok := readPhotoFile(w, r)
	if !ok {
		return
	}

	// One photo at a time (NF9): decoding a 4 000 px image takes tens of MB, and two
	// at once could exceed the pod's memory. A second upload waits for the first;
	// sending a value into a full channel blocks until the holder takes it back out.
	select {
	case h.photoSlot <- struct{}{}:
		defer func() { <-h.photoSlot }()
	case <-r.Context().Done():
		return // the client went away while waiting: nobody reads the answer
	}

	photo, err := images.Process(data)
	switch {
	case errors.Is(err, images.ErrFormat):
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_format", msgPhotoFormat)
		return
	case errors.Is(err, images.ErrTooLarge):
		writeError(w, http.StatusUnprocessableEntity, "invalid_photo", msgPhotoTooLarge)
		return
	case errors.Is(err, images.ErrUnreadable):
		writeError(w, http.StatusUnprocessableEntity, "invalid_photo", msgPhotoInvalid)
		return
	case err != nil:
		h.internalError(w, r, err)
		return
	}

	id, err := h.cfg.Store.CreatePhoto(r.Context(), photo)
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, photoJSON{ID: id})
}

// readPhotoFile returns the content of the "file" part, at most maxPhotoBytes. The
// parts are streamed rather than parsed with ParseMultipartForm, which writes big
// files to a temporary directory: the container's file system is read-only. On
// failure it has already answered and returns false.
func readPhotoFile(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", msgPhotoNoFile)
		return nil, false
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "bad_request", msgPhotoNoFile)
			return nil, false
		}
		if err != nil {
			uploadError(w, err)
			return nil, false
		}
		if part.FormName() != "file" {
			continue
		}
		// Reading one byte past the limit tells "exactly the limit" from "too big".
		data, err := io.ReadAll(io.LimitReader(part, maxPhotoBytes+1))
		if err != nil {
			uploadError(w, err)
			return nil, false
		}
		if len(data) > maxPhotoBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "too_large", msgPhotoTooHeavy)
			return nil, false
		}
		return data, true
	}
}

// uploadError answers a failure to read the body: 413 past MaxBytesReader's limit,
// 400 for a broken multipart body.
func uploadError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", msgPhotoTooHeavy)
		return
	}
	writeError(w, http.StatusBadRequest, "bad_request", msgPhotoBadUpload)
}

// getPhoto serves one size of a photo as a JPEG file, cached by the browser.
func (h *handler) getPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	size := images.Size(r.URL.Query().Get("size"))
	if size != images.SizeFull && size != images.SizeCard {
		writeError(w, http.StatusUnprocessableEntity, "invalid_size", msgPhotoSize)
		return
	}
	data, err := h.cfg.Store.GetPhoto(r.Context(), id, size)
	if errors.Is(err, recipe.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", recipe.MsgPhotoNotFound)
		return
	}
	if err != nil {
		h.internalError(w, r, err)
		return
	}
	hdr := w.Header()
	hdr.Set("Content-Type", "image/jpeg")
	hdr.Set("Content-Length", strconv.Itoa(len(data)))
	hdr.Set("Cache-Control", photoCacheControl) // replaces the no-store of securityHeaders
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(data); err != nil {
		slog.Warn("write response", "error", err)
	}
}
