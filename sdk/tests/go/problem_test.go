package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

// problemServer answers getCve with a declared 404 problem, an undeclared 418
// problem and a plain text 502 (capability sdk-generation, "Typed error access").
func problemServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/cves/CVE-2024-0404":
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"title":"Not Found","status":404,"detail":"no enabled CVE feed has CVE-2024-0404"}`))
		case "/v1/cves/CVE-2024-0418":
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusTeapot)
			_, _ = w.Write([]byte(`{"title":"I'm a teapot","status":418,"detail":"undeclared"}`))
		default:
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("bad gateway"))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func call(t *testing.T, srv *httptest.Server, id string) (error, *http.Response) {
	t.Helper()
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: srv.URL}}
	_, resp, err := vulnfeed.NewAPIClient(cfg).CveAPI.GetCve(context.Background(), id).Execute()
	if err == nil {
		t.Fatalf("GetCve(%s) succeeded, want an error", id)
	}
	return err, resp
}

// op: getCve
// sdk-generation: Declared not found
func TestProblemDeclaredNotFound(t *testing.T) {
	err, resp := call(t, problemServer(t), "CVE-2024-0404")
	status, model := vulnfeed.AsProblem(err, resp)
	if status != 404 || model == nil || model.GetTitle() != "Not Found" || model.GetDetail() != "no enabled CVE feed has CVE-2024-0404" {
		t.Fatalf("AsProblem = %d, %+v", status, model)
	}
}

// op: getCve
// sdk-generation: Undeclared status
func TestProblemUndeclaredStatus(t *testing.T) {
	err, resp := call(t, problemServer(t), "CVE-2024-0418")
	status, model := vulnfeed.AsProblem(err, resp)
	if status != 418 || model == nil || model.GetTitle() != "I'm a teapot" {
		t.Fatalf("AsProblem = %d, %+v", status, model)
	}
}

// op: getCve
// sdk-generation: Body that is not a problem
func TestProblemBodyThatIsNotAProblem(t *testing.T) {
	err, resp := call(t, problemServer(t), "CVE-2024-0502")
	status, model := vulnfeed.AsProblem(err, resp)
	if status != 502 || model != nil {
		t.Fatalf("AsProblem = %d, %+v", status, model)
	}
}

// op: getCve
// sdk-customization: Readable Go error text (Title and detail, Members missing)
//
// The stock 7.25.0 formatErrorMessage printed ErrorModel's *string fields with
// %s, so err.Error() read "422 Unprocessable Entity %!s(*string=0x78c14ef93e40)" (SDK-13).
func TestProblemErrorTextIsReadable(t *testing.T) {
	cases := []struct {
		name, body, want string
	}{
		{"title and detail", `{"title":"Invalid CVE ID","status":422,"detail":"cveId must look like CVE-2024-1234"}`,
			"422 Unprocessable Entity Invalid CVE ID (cveId must look like CVE-2024-1234)"},
		{"title only", `{"title":"Invalid CVE ID","status":422}`, "422 Unprocessable Entity Invalid CVE ID"},
		{"detail only", `{"status":422,"detail":"cveId must look like CVE-2024-1234"}`,
			"422 Unprocessable Entity (cveId must look like CVE-2024-1234)"},
		{"neither", `{"status":422}`, "422 Unprocessable Entity"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/problem+json")
				w.WriteHeader(http.StatusUnprocessableEntity)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)
			err, _ := call(t, srv, "CVE-2024-0422")
			if got := err.Error(); got != tc.want || strings.Contains(got, "%!") {
				t.Fatalf("err.Error() = %q, want %q", got, tc.want)
			}
		})
	}
}
