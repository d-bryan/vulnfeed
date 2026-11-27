# Spec Delta

## MODIFIED Requirements

### Requirement: Images carry the upstream licences
The `serve` and `ingest` images SHALL each carry, under `/usr/share/doc/vulnfeed/third_party/`, the licence files of every module linked into the `vulnfeed` binary except the project's own, generated at image build time from the module graph `go.mod` pins, one directory per module path. Nothing under that directory SHALL come from a file committed to the repository. This is new behaviour. (CON-004; review CR-045)

#### Scenario: Licence texts in both images
- **WHEN** the files of either image are listed
- **THEN** `/usr/share/doc/vulnfeed/third_party/` holds a licence file for each of `github.com/vulsio/go-cve-dictionary`, `github.com/vulsio/go-cpe-dictionary`, `github.com/vulsio/goval-dictionary` and `github.com/vulsio/windows-vuln-feed`
- **AND** each matches the licence file of that module at the version `go.mod` pins

#### Scenario: Every linked module is covered
- **WHEN** the module list of the binary in either image is compared with the directories under `/usr/share/doc/vulnfeed/third_party/`
- **THEN** every linked module other than `github.com/d-bryan/vulnfeed` has a licence file there

#### Scenario: Serve image stays minimal
- **WHEN** the `serve` image is inspected
- **THEN** it still contains no `git` and no shell

### Requirement: Images carry the project licence
The `serve` and `ingest` images SHALL each carry the repository's own `LICENSE`, unchanged, at `/usr/share/doc/vulnfeed/LICENSE`, beside the generated licences under `/usr/share/doc/vulnfeed/third_party/`. This is new behaviour. (CON-004)

#### Scenario: Project licence in both images
- **WHEN** the file `/usr/share/doc/vulnfeed/LICENSE` is read from a container created from either image
- **THEN** it is byte-for-byte equal to the repository's root `LICENSE`

#### Scenario: Upstream licences still beside it
- **WHEN** the files under `/usr/share/doc/vulnfeed/third_party/` are read from a container created from either image
- **THEN** the four upstream modules' licence files are there, each equal to the module's file at the pinned version in the Go module cache

#### Scenario: Read without a shell
- **WHEN** the check reads the licence files from the `serve` image
- **THEN** it copies them out of a created, never-started container, so the image still needs no shell
