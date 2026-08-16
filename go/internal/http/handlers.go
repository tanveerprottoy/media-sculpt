package http

import (
	"log/slog"
	"net/http"
)

// Handlers holds the HTTP handlers and their dependencies.
type Handlers struct {
	logger *slog.Logger
}

// newHandlers wires the handler set. Dependencies (media service, storage,
// queue) will be injected here as they are implemented.
func newHandlers(logger *slog.Logger) *Handlers {
	return &Handlers{logger: logger}
}

// health reports liveness.
func (h *Handlers) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// upload accepts a media file and hands it to the media service. Media
// processing is not implemented yet; this endpoint is a placeholder that
// validates the request and returns a not-implemented response.
func (h *Handlers) upload(w http.ResponseWriter, r *http.Request) {
	const maxUploadSize = 100 << 20 // 100 MB
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	// TODO: hand the file to the media service for processing once it exists.
	_ = header
	h.logger.Info("upload received",
		"filename", header.Filename,
		"size", header.Size,
		"content_type", header.Header.Get("Content-Type"),
	)

	writeJSON(w, http.StatusNotImplemented, map[string]string{
		"message": "upload accepted but media processing is not implemented yet",
	})
}
