package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
)

// MaxReportBytes is the largest accepted CSP report body (32 KiB).
const MaxReportBytes = 32 * 1024

// Handler receives CSP reports on POST /reports and logs the JSON it receives.
type Handler struct {
	Log *log.Logger
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/reports" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxReportBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			h.logf("error: CSP report body too large (limit %d bytes): %v", MaxReportBytes, err)
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		h.logf("error: could not read CSP report body: %v", err)
		http.Error(w, "could not read request body", http.StatusBadRequest)
		return
	}

	// Reports from browsers use application/json or application/csp-report.
	// Anything explicitly declared as a different format is ignored.
	if !isJSONContentType(r.Header.Get("Content-Type")) {
		return
	}
	if !json.Valid(body) {
		return
	}

	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		return
	}
	h.logf("CSP report:\n%s", pretty.String())
}

func (h *Handler) logf(format string, args ...any) {
	if h.Log != nil {
		h.Log.Printf(format, args...)
	}
}

func isJSONContentType(header string) bool {
	if strings.TrimSpace(header) == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil {
		return false
	}
	mediaType = strings.ToLower(mediaType)
	switch mediaType {
	case "application/json", "application/csp-report", "application/reports+json":
		return true
	default:
		return strings.HasSuffix(mediaType, "+json")
	}
}
