package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/inconshreveable/log15"
)

// upstreamLogHandler routes log15, which all three vulsio upstreams log
// through, into logger (spec service-cli, "Structured logs";
// add-ingest-framework design D6). log15's root logger otherwise writes
// logfmt to standard output.
//
// Levels map Crit and Error to ERROR, Warn to WARN, Info to INFO and Debug
// to DEBUG; the upstream key "err" becomes "error"; every line carries
// logger=upstream. The record keeps log15's timestamp.
func upstreamLogHandler(logger *slog.Logger) log15.Handler {
	h := logger.Handler()
	return log15.FuncHandler(func(r *log15.Record) error {
		ctx := context.Background()
		level := upstreamLevel(r.Lvl)
		if !h.Enabled(ctx, level) {
			return nil
		}
		rec := slog.NewRecord(r.Time, level, r.Msg, 0)
		rec.AddAttrs(slog.String("logger", "upstream"))
		for i := 0; i < len(r.Ctx); i += 2 {
			key := fmt.Sprint(r.Ctx[i])
			if key == "err" {
				key = "error"
			}
			var val any = "MISSING VALUE"
			if i+1 < len(r.Ctx) {
				val = r.Ctx[i+1]
			}
			rec.AddAttrs(slog.Any(key, val))
		}
		return h.Handle(ctx, rec)
	})
}

// upstreamLevel maps a log15 level to an slog level.
func upstreamLevel(l log15.Lvl) slog.Level {
	switch l {
	case log15.LvlCrit, log15.LvlError:
		return slog.LevelError
	case log15.LvlWarn:
		return slog.LevelWarn
	case log15.LvlInfo:
		return slog.LevelInfo
	default:
		return slog.LevelDebug
	}
}
