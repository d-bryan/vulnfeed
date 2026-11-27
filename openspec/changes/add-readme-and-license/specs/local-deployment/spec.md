# Spec Delta

## ADDED Requirements

### Requirement: Images carry the project licence
The `serve` and `ingest` images SHALL each carry the repository's own `LICENSE`, unchanged, at `/usr/share/doc/vulnfeed/LICENSE`, beside the upstream licences under `/usr/share/doc/vulnfeed/third_party/`. This is new behaviour. (CON-004)

#### Scenario: Project licence in both images
- **WHEN** the file `/usr/share/doc/vulnfeed/LICENSE` is read from a container created from either image
- **THEN** it is byte-for-byte equal to the repository's root `LICENSE`

#### Scenario: Upstream licences still beside it
- **WHEN** the files under `/usr/share/doc/vulnfeed/third_party/` are read from a container created from either image
- **THEN** each upstream `LICENSE` is byte-for-byte equal to the repository's copy in `third_party/`

#### Scenario: Read without a shell
- **WHEN** the check reads the licence files from the `serve` image
- **THEN** it copies them out of a created, never-started container, so the image still needs no shell
