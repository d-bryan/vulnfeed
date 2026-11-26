package api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
)

// Unavailable is the 503 a source module answers while its database cannot
// be reached. Its body is the module's own sentinel text, such as "the CVE
// database is unavailable", which names no host, role or password
// (lift-shared-module-code design D2).
func Unavailable(unavailable error) error {
	return huma.Error503ServiceUnavailable(unavailable.Error())
}

// ReadError maps a source module's read failure to its API error
// (lift-shared-module-code design D2, O1):
//   - an API error, such as Paginate's 422 for a cursor the operation did not
//     return, passes as it is;
//   - an error wrapping unavailable, the module's sentinel, is a 503;
//   - anything else is logged at ERROR and answered with a 500 naming only
//     the label, such as "reading CVE data failed", so the cause stays out of
//     the response.
func ReadError(ctx context.Context, logger *slog.Logger, err, unavailable error, label string) error {
	var se huma.StatusError
	switch {
	case errors.As(err, &se):
		return err
	case errors.Is(err, unavailable):
		return Unavailable(unavailable)
	}
	msg := "reading " + label + " data failed"
	logger.ErrorContext(ctx, msg, "error", err)
	return huma.Error500InternalServerError(msg)
}
