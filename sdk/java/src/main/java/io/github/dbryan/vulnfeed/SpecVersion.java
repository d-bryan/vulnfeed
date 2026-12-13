// Spec version constants (vulnfeed-sdk, SPEC-002 section 4.6). Generated from codegen/templates/java/SpecVersion.mustache; do not edit.
package io.github.dbryan.vulnfeed;

/** Which server contract and tools generated this SDK. */
public final class SpecVersion {
  /**
   * The server version the SDK was generated from: vX.Y.Z when the spec is that server release's,
   * else vX.Y.Z+&lt;short commit&gt; of the last commit that changed the spec.
   */
  public static final String SERVER_TAG = "v0.1.3+0a3515d";

  /** SHA-256 of the server's OpenAPI 3.0 file the SDK was generated from. */
  public static final String SPEC_SHA256 = "cbef65c7283e4ef7b7731f4f2df406c25e04c8c33147ead5c9ea8c220d4885de";

  /** This SDK's version. */
  public static final String SDK_VERSION = "0.1.4";

  /** The openapi-generator version that generated it. */
  public static final String GENERATOR_VERSION = "7.25.0";

  private SpecVersion() {}
}
