// A net/http middleware that looks a CVE up in vulnfeed,
// attaches it to the request and leaves the reply to the
// handler. Usage: go run .
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

const defaultURL = "http://127.0.0.1:8080"

// ctxKey is unexported, so no other package can read or
// replace the CVE in the request context.
type ctxKey struct{}

type service struct {
	cve *vulnfeed.CveAPIService
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}

// enrich reads ?cve=, calls getCve with a 5 second timeout and
// passes the result on in the request context. A vulnfeed 404
// is a 404 here; any other failure, a timeout included, is a
// 502. The call also stops if the client hangs up, because its
// context comes from the request.
func (s *service) enrich(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request,
	) {
		id := r.URL.Query().Get("cve")
		if id == "" {
			fail(w, http.StatusBadRequest, "cve is required")
			return
		}
		ctx, cancel := context.WithTimeout(
			r.Context(), 5*time.Second)
		defer cancel()
		cve, resp, err := s.cve.GetCve(ctx, id).Execute()
		if err != nil {
			status, problem := vulnfeed.AsProblem(err, resp)
			if status == http.StatusNotFound {
				fail(w, http.StatusNotFound, id+" not found")
				return
			}
			// The SDK's error string prints Title and Detail
			// as pointers, so log the problem's own fields.
			if problem != nil {
				log.Printf("getCve: %d %s", status,
					problem.GetDetail())
			} else {
				log.Println("getCve:", err)
			}
			fail(w, http.StatusBadGateway,
				"vulnfeed lookup failed")
			return
		}
		ctx = context.WithValue(r.Context(), ctxKey{}, cve)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type triageReply struct {
	CVE       string     `json:"cve"`
	Summary   string     `json:"summary"`
	Published *time.Time `json:"published"`
}

// triage answers from the CVE that enrich attached.
func triage(w http.ResponseWriter, r *http.Request) {
	cve, ok := r.Context().Value(ctxKey{}).(*vulnfeed.CveDetail)
	if !ok {
		fail(w, http.StatusInternalServerError, "no CVE attached")
		return
	}
	out := triageReply{CVE: cve.CveId}
	if len(cve.Nvd) > 0 {
		out.Published = cve.Nvd[0].PublishedDate
		if d := cve.Nvd[0].Descriptions; len(d) > 0 {
			out.Summary = d[0].Value
		}
	}
	reply(w, http.StatusOK, out)
}

func main() {
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{
		URL: cmp.Or(os.Getenv("VULNFEED_URL"), defaultURL),
	}}
	svc := &service{cve: vulnfeed.NewAPIClient(cfg).CveAPI}

	mux := http.NewServeMux()
	mux.Handle("GET /triage",
		svc.enrich(http.HandlerFunc(triage)))
	srv := &http.Server{
		Addr:              "127.0.0.1:9090",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
