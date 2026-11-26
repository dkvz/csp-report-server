package server

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHandler() (*Handler, *bytes.Buffer) {
	var logs bytes.Buffer
	return &Handler{Log: log.New(&logs, "", 0)}, &logs
}

func TestHandlerLogsIndentedReport(t *testing.T) {
	handler, logs := testHandler()
	req := httptest.NewRequest(http.MethodPost, "/reports", strings.NewReader(`{"a":1,"b":{"c":2}}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	want := "CSP report:\n{\n  \"a\": 1,\n  \"b\": {\n    \"c\": 2\n  }\n}\n"
	if got := logs.String(); got != want {
		t.Errorf("log = %q, want %q", got, want)
	}
}

func TestHandlerAcceptsCSPReportContentTypeAndMissingContentType(t *testing.T) {
	for _, contentType := range []string{"application/csp-report", "application/reports+json", ""} {
		t.Run(contentType, func(t *testing.T) {
			handler, logs := testHandler()
			req := httptest.NewRequest(http.MethodPost, "/reports", strings.NewReader(`{"csp-report":{}}`))
			if contentType != "" {
				req.Header.Set("Content-Type", contentType)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if !strings.Contains(logs.String(), `"csp-report": {}`) {
				t.Errorf("report was not logged: %q", logs.String())
			}
		})
	}
}

func TestHandlerAcceptsReportAtSizeLimit(t *testing.T) {
	handler, logs := testHandler()
	body := `{"data":"` + strings.Repeat("a", MaxReportBytes-len(`{"data":""}`)) + `"}`
	if len(body) != MaxReportBytes {
		t.Fatalf("test body length = %d, want %d", len(body), MaxReportBytes)
	}
	req := httptest.NewRequest(http.MethodPost, "/reports", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(logs.String(), "CSP report:") {
		t.Errorf("report was not logged: %q", logs.String())
	}
}

func TestHandlerRejectsOversizedReport(t *testing.T) {
	handler, logs := testHandler()
	req := httptest.NewRequest(http.MethodPost, "/reports", strings.NewReader(strings.Repeat("a", MaxReportBytes+1)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	if !strings.Contains(logs.String(), "body too large") {
		t.Errorf("oversized body was not logged as an error: %q", logs.String())
	}
}

func TestHandlerIgnoresNonJSONAndInvalidJSON(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
	}{
		{name: "invalid JSON", contentType: "application/json", body: `{"a":`},
		{name: "trailing data", contentType: "application/json", body: `{"a":1} trailing`},
		{name: "empty body", contentType: "application/json", body: ""},
		{name: "plain text", contentType: "text/plain", body: `{"a":1}`},
		{name: "form data", contentType: "application/x-www-form-urlencoded", body: `a=1`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, logs := testHandler()
			req := httptest.NewRequest(http.MethodPost, "/reports", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if logs.Len() != 0 {
				t.Errorf("ignored report was logged: %q", logs.String())
			}
		})
	}
}

func TestHandlerRestrictsPathAndMethod(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "GET report", method: http.MethodGet, path: "/reports", want: http.StatusMethodNotAllowed},
		{name: "PUT report", method: http.MethodPut, path: "/reports", want: http.StatusMethodNotAllowed},
		{name: "other path", method: http.MethodPost, path: "/other", want: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, logs := testHandler()
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{"a":1}`))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
			if logs.Len() != 0 {
				t.Errorf("rejected request was logged: %q", logs.String())
			}
		})
	}
}
