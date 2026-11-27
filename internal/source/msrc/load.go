package msrc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Load implements ingest.Source: it loads the whole MSRC feed through
// sourceDSN, the ingest role's DSN with search_path set to msrc (design D6):
//
//  1. migrate the msrc tables (D5);
//  2. resolve sources.msrc.ref to a commit (D2);
//  3. if that commit is the one loaded, record it and stop (O8);
//  4. download both files at that commit, before any transaction opens;
//  5. in one transaction, delete every row and copy in both files through
//     the streaming decoders, which check each record (D3), then record the
//     commit and commit;
//  6. report the commit as the loaded version (D7).
//
// Any error before the commit leaves the earlier rows as they were (spec
// msrc-source, "A failed MSRC load keeps the data"; ADR-006).
func (s *Source) Load(ctx context.Context, sourceDSN string, _ ingest.Item) error {
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		return fmt.Errorf("connect to the msrc schema: %w", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	if err := migrate(ctx, conn); err != nil {
		return err
	}
	f, err := s.newFetcher()
	if err != nil {
		return err
	}
	sha, err := f.resolve(ctx, s.cfg.Ref)
	if err != nil {
		return err
	}

	loaded, err := loadedCommit(ctx, conn)
	if err != nil {
		return err
	}
	if loaded == sha {
		s.setLoaded(sha)
		return nil
	}

	dir, err := os.MkdirTemp("", "vulnfeed-msrc-*")
	if err != nil {
		return fmt.Errorf("create a temporary directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	vulnPath, err := f.download(ctx, sha, vulnerabilityFile, dir)
	if err != nil {
		return err
	}
	supPath, err := f.download(ctx, sha, supersedenceFile, dir)
	if err != nil {
		return err
	}

	if err := s.replace(ctx, conn, sha, vulnPath, supPath); err != nil {
		return fmt.Errorf("load msrc data at commit %s: %w", sha, err)
	}
	s.setLoaded(sha)
	return nil
}

// setLoaded records the commit a successful Load loaded (design D7).
func (s *Source) setLoaded(sha string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loaded = sha
}

// loadedCommit is the commit of the data in the tables, or "" if none.
func loadedCommit(ctx context.Context, conn *pgx.Conn) (string, error) {
	var sha string
	err := conn.QueryRow(ctx, `SELECT commit_sha FROM load_meta`).Scan(&sha)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the loaded msrc commit: %w", err)
	}
	return sha, nil
}

// replace swaps every MSRC row for the two files' contents in one
// transaction. DELETE, not TRUNCATE: a reader under READ COMMITTED keeps
// seeing the old rows until the commit, and is never blocked (design D6).
func (s *Source) replace(ctx context.Context, conn *pgx.Conn, sha, vulnPath, supPath string) error {
	vf, err := openGzip(vulnPath, s.maxDecompressed)
	if err != nil {
		return fmt.Errorf("%s: %w", vulnerabilityFile, err)
	}
	defer func() { _ = vf.Close() }()
	sf, err := openGzip(supPath, s.maxDecompressed)
	if err != nil {
		return fmt.Errorf("%s: %w", supersedenceFile, err)
	}
	defer func() { _ = sf.Close() }()

	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		for _, stmt := range []string{`DELETE FROM vulnerabilities`, `DELETE FROM kb_supersedence`} {
			if _, err := tx.Exec(ctx, stmt); err != nil {
				return err
			}
		}
		if err := copyVulnerabilities(ctx, tx, vf); err != nil {
			return err
		}
		if err := copySupersedence(ctx, tx, sf); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO load_meta (singleton, commit_sha, loaded_at) VALUES (true, $1, now())
			ON CONFLICT (singleton) DO UPDATE SET commit_sha = EXCLUDED.commit_sha, loaded_at = EXCLUDED.loaded_at`, sha); err != nil {
			return err
		}
		if s.beforeCommit != nil {
			s.beforeCommit()
		}
		return nil
	})
}

// errNoRecords is the failure of a file that stores no record.
var errNoRecords = errors.New("no records")

// copyVulnerabilities streams the vulnerability file into its table: one
// row per record holding upstream's JSON (design D4). A repeated CVE ID
// fails on the primary key.
func copyVulnerabilities(ctx context.Context, tx pgx.Tx, r io.Reader) error {
	recs, err := newVulnerabilities(r)
	if err != nil {
		return err
	}
	n, err := tx.CopyFrom(ctx, pgx.Identifier{"vulnerabilities"}, []string{"cve_id", "record"},
		pgx.CopyFromFunc(func() ([]any, error) {
			v, err := recs.Next()
			if err != nil || v == nil {
				return nil, err
			}
			b, err := json.Marshal(v)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", vulnerabilityFile, v.CVEID, err)
			}
			return []any{v.CVEID, json.RawMessage(b)}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy %s: %w", vulnerabilityFile, err)
	}
	// An empty file would replace the source with nothing; failing here rolls
	// the deletes back (design D10).
	if n == 0 {
		return fmt.Errorf("%s: %w", vulnerabilityFile, errNoRecords)
	}
	return nil
}

// copySupersedence streams the supersedence file into its table: one row
// per superseded KB with its successors in upstream's order (design D4).
func copySupersedence(ctx context.Context, tx pgx.Tx, r io.Reader) error {
	recs, err := newSupersedences(r)
	if err != nil {
		return err
	}
	n, err := tx.CopyFrom(ctx, pgx.Identifier{"kb_supersedence"}, []string{"kb_id", "superseded_by"},
		pgx.CopyFromFunc(func() ([]any, error) {
			e, err := recs.Next()
			if err != nil || e == nil {
				return nil, err
			}
			return []any{e.KBID, e.Supersededby.KBIDs}, nil
		}))
	if err != nil {
		return fmt.Errorf("copy %s: %w", supersedenceFile, err)
	}
	// Entries without a successor are skipped by the decoder, so a file of
	// them carries no supersedence and counts as empty (design D10).
	if n == 0 {
		return fmt.Errorf("%s: %w", supersedenceFile, errNoRecords)
	}
	return nil
}
