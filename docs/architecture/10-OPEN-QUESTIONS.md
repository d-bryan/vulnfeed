# Open Questions: vulnerability-feed

| ID | Priority | Question | Why it changes a decision | Working assumption | Owner | Evidence needed |
|---|---|---|---|---|---|---|
| Q-001 | medium | Stale threshold: one default for all sources, or per source? | Frozen feeds (Amazon Linux 2) will always show `stale` under one value | Configurable per source, with one global default | Dylan | Phase 1 and 2 observation of update cadence |
| Q-002 | low | Exit code value for partial-success ingest | Scripts and cron jobs depend on it | A distinct non-zero code, documented | Dylan | none |
| Q-003 | low | Keep the JVN advisory endpoint in the spec while JVN is off by default? | BR-002 keeps the SDK shape independent of config | Yes, per BR-002 | Dylan | none |
| Q-004 | low | Keep the batch limit equal to the page size (50)? | Payload size against round trips | Yes | Dylan | First-page latency measurement |
| Q-005 | high | Why did vulsio disable scheduled fetch CI in go-cve #529 and goval #547? | A wind-down would push toward reading `vuls-data-raw-*` directly | Maintenance continues | Dylan | Read the PRs; watch upstream notices |
| Q-006 | medium | Do SLES 12, and Fedora 44 and 45, load as configured? | They may need dropping from config | They load | Dylan | Spike S3 |
| Q-007 | low | When will upstream or the vendors support Ubuntu 26.04, SLES 16 and RHEL 10? | Each is a config change once supported | Not before v0.1.0 | Dylan | Upstream releases; Red Hat OVAL index |
