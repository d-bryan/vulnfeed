// Spec version constants (vulnfeed-sdk, SPEC-002 section 4.6). Generated from templates/java/SpecVersion.mustache; do not edit.
package io.github.dbryan.vulnfeed;

/** Which server contract and tools generated this SDK. */
public final class SpecVersion {
  /** The d-bryan/vulnfeed release the SDK was generated from. */
  public static final String SERVER_TAG = "v0.1.0";

  /** SHA-256 of the server's OpenAPI 3.0 file the SDK was generated from. */
  public static final String SPEC_SHA256 = "21d03a1a8ce6f408123c67649091755b1272495e0cfe9268e27db8a58b000342";

  /** This SDK's version. */
  public static final String SDK_VERSION = "0.1.0";

  /** The openapi-generator version that generated it. */
  public static final String GENERATOR_VERSION = "7.25.0";

  private SpecVersion() {}
}
