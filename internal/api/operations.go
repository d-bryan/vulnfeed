package api

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// lowerCamel matches an operation ID in lower camel case (spec api-contract,
// "Operation identity"). Acronyms are written as words: getCve, not getCVE.
var lowerCamel = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)

// registerModules calls each module and turns a registration panic (Huma
// panics on duplicate operation IDs and schema names) into an error.
func registerModules(hapi huma.API, modules []Module) error {
	for _, m := range modules {
		if err := registerModule(hapi, m); err != nil {
			return err
		}
	}
	return nil
}

func registerModule(hapi huma.API, m Module) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = describePanic(hapi.OpenAPI(), r)
		}
	}()
	m(hapi)
	return nil
}

const dupOpPrefix = "duplicate operation ID: "

// describePanic converts a registration panic into an error, naming the
// operation that already holds a duplicated operation ID.
func describePanic(oapi *huma.OpenAPI, r any) error {
	msg := fmt.Sprint(r)
	if id, ok := strings.CutPrefix(msg, dupOpPrefix); ok {
		for _, op := range operations(oapi) {
			if op.OperationID == id {
				return fmt.Errorf("duplicate operationId %s: already used by %s %s", id, op.Method, op.Path)
			}
		}
	}
	return fmt.Errorf("register operations: %s", msg)
}

// validateOperations checks every operation's identity: an explicit, unique,
// lower-camel-case operationId and exactly one tag.
func validateOperations(oapi *huma.OpenAPI) error {
	var errs []error
	for _, op := range operations(oapi) {
		where := op.Method + " " + op.Path
		switch {
		case op.OperationID == "":
			errs = append(errs, fmt.Errorf("%s: missing operationId", where))
		case !lowerCamel.MatchString(op.OperationID):
			errs = append(errs, fmt.Errorf("%s: operationId %q is not lower camel case", where, op.OperationID))
		}
		if len(op.Tags) != 1 {
			errs = append(errs, fmt.Errorf("%s: want exactly one tag, got %d", where, len(op.Tags)))
		}
	}
	return errors.Join(errs...)
}

// operations lists every operation in the document, sorted by path then
// method, so errors come out in a stable order.
func operations(oapi *huma.OpenAPI) []*huma.Operation {
	paths := make([]string, 0, len(oapi.Paths))
	for p := range oapi.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var ops []*huma.Operation
	for _, p := range paths {
		item := oapi.Paths[p]
		for _, op := range []*huma.Operation{
			item.Get, item.Put, item.Post, item.Delete,
			item.Options, item.Head, item.Patch, item.Trace,
		} {
			if op != nil {
				ops = append(ops, op)
			}
		}
	}
	return ops
}
