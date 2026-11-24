package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// problemFallback serves requests that no route handles, which the mux would
// answer in plain text (404, or 405 when only the method is wrong), as RFC
// 9457 problem+json, keeping the mux's Allow header (spec api-contract,
// "Errors are problem+json").
func problemFallback(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		// Let the mux decide the status (404 or 405) and the Allow header,
		// but drop its plain-text body.
		capture := &statusCapture{header: http.Header{}}
		h.ServeHTTP(capture, r)
		status := capture.status
		if status == 0 {
			status = http.StatusNotFound
		}
		if allow := capture.header.Get("Allow"); allow != "" {
			w.Header().Set("Allow", allow)
		}

		detail := fmt.Sprintf("no operation at %s", r.URL.Path)
		if status == http.StatusMethodNotAllowed {
			detail = fmt.Sprintf("method %s is not allowed at %s", r.Method, r.URL.Path)
		}
		writeProblem(w, huma.NewError(status, detail))
	})
}

// writeProblem writes a huma error as application/problem+json.
func writeProblem(w http.ResponseWriter, se huma.StatusError) {
	body, err := json.Marshal(se)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(se.GetStatus())
	_, _ = w.Write(body)
}

// statusCapture records a handler's status code and headers and discards
// its body.
type statusCapture struct {
	header http.Header
	status int
}

func (c *statusCapture) Header() http.Header { return c.header }

func (c *statusCapture) WriteHeader(status int) {
	if c.status == 0 {
		c.status = status
	}
}

func (c *statusCapture) Write(b []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	return len(b), nil
}
