// A net/http middleware that looks a CVE up in vulnfeed, attaches it to the
// request and leaves the reply to the handler. Usage: go run .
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

// ctxKey is unexported, so no other package can read or replace the CVE.
type ctxKey struct{}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// enrich reads ?cve=, calls getCve with a 5 second timeout and passes the
// result on in the request context. A vulnfeed 404 is a 404 here; any other
// failure, a timeout included, is a 502.
func enrich(api *vulnfeed.CveAPIService, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("cve")
		if id == "" {
			reply(w, 400, map[string]string{"error": "cve is required"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		cve, resp, err := api.GetCve(ctx, id).Execute()
		if err != nil {
			if status, _ := vulnfeed.AsProblem(err, resp); status == 404 {
				reply(w, 404, map[string]string{"error": id + " not found"})
				return
			}
			log.Println("getCve:", err)
			reply(w, 502, map[string]string{"error": "vulnfeed lookup failed"})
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
		reply(w, 500, map[string]string{"error": "no CVE attached"})
		return
	}
	out := triageReply{CVE: cve.CveId}
	if len(cve.Nvd) > 0 {
		out.Published = cve.Nvd[0].PublishedDate
		if d := cve.Nvd[0].Descriptions; len(d) > 0 {
			out.Summary = d[0].Value
		}
	}
	reply(w, 200, out)
}

func main() {
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{
		URL: cmp.Or(os.Getenv("VULNFEED_URL"), "http://127.0.0.1:8080"),
	}}
	api := vulnfeed.NewAPIClient(cfg).CveAPI

	mux := http.NewServeMux()
	mux.Handle("GET /triage", enrich(api, http.HandlerFunc(triage)))
	log.Fatal(http.ListenAndServe("127.0.0.1:9090", mux))
}
