# Spec Delta

## MODIFIED Requirements

### Requirement: Local ports only
The integration stack SHALL publish its ports on `127.0.0.1` only: the full API on `8080` and the partial API on `8081`, or on the ports `VULNFEED_FULL_PORT` and `VULNFEED_PARTIAL_PORT` name when they are set.

#### Scenario: Port bindings
- **WHEN** the integration stack is running
- **THEN** no service listens on an address other than `127.0.0.1`

#### Scenario: Moved ports
- **GIVEN** `VULNFEED_FULL_PORT=18080` and `VULNFEED_PARTIAL_PORT=18081`
- **WHEN** `make test-integration` starts the stack
- **THEN** the APIs are published on `127.0.0.1:18080` and `127.0.0.1:18081`, and the tests receive `VULNFEED_URL` and `VULNFEED_PARTIAL_URL` for those ports
