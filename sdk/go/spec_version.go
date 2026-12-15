// Spec version constants (vulnfeed-sdk, SPEC-002 section 4.6). Generated from codegen/templates/go/spec_version.mustache; do not edit.

package vulnfeed

// Spec version constants, named the same in every SDK.
const (
	// SERVER_TAG is the server version the SDK was generated from: vX.Y.Z when
	// the spec is that server release's, else vX.Y.Z+<short commit> of the last
	// commit that changed the spec.
	SERVER_TAG = "v0.1.3+0a3515d"
	// SPEC_SHA256 is the SHA-256 of the server's OpenAPI 3.0 file the SDK was generated from.
	SPEC_SHA256 = "cbef65c7283e4ef7b7731f4f2df406c25e04c8c33147ead5c9ea8c220d4885de"
	// SDK_VERSION is this SDK's version.
	SDK_VERSION = "0.1.5"
	// GENERATOR_VERSION is the openapi-generator version that generated it.
	GENERATOR_VERSION = "7.25.0"
)
