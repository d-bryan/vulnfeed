// Typed error access (vulnfeed-sdk, SPEC-002 section 4.6a). Generated from
// codegen/templates/go/problem.mustache; do not edit.

package vulnfeed

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
)

// AsProblem returns the HTTP status of a failed call and, when the body is a
// problem document, its ErrorModel, for any status, declared or not. Pass the
// error and the *http.Response that Execute returned; a nil response gives 0.
func AsProblem(err error, resp *http.Response) (int, *ErrorModel) {
	status := 0
	if resp != nil {
		status = resp.StatusCode
	}
	var apiErr *GenericOpenAPIError
	if !errors.As(err, &apiErr) {
		return status, nil
	}
	if model, ok := apiErr.Model().(ErrorModel); ok {
		return status, &model
	}
	body := bytes.TrimSpace(apiErr.Body())
	if len(body) == 0 || body[0] != '{' {
		return status, nil
	}
	var model ErrorModel
	if json.Unmarshal(body, &model) != nil {
		return status, nil
	}
	return status, &model
}
