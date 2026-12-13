// Typed error access (vulnfeed-sdk, SPEC-002 section 4.6a). Generated from
// codegen/templates/java/Problems.mustache; do not edit.
package io.github.dbryan.vulnfeed;

import io.github.dbryan.vulnfeed.model.ErrorModel;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import java.util.Optional;

/** The HTTP status of a failed call and, when the body is a problem document, its ErrorModel. */
public final class Problems {
  private static final ObjectMapper MAPPER = ApiClient.createDefaultObjectMapper();

  private Problems() {}

  /** The HTTP status of the failed call. */
  public static int status(ApiException e) {
    return e.getCode();
  }

  /** The body as an ErrorModel, for any status, declared or not; empty when the body is not a problem document. */
  public static Optional<ErrorModel> errorModel(ApiException e) {
    String body = e.getResponseBody();
    if (body == null || body.isBlank()) {
      return Optional.empty();
    }
    try {
      JsonNode node = MAPPER.readTree(body);
      if (node == null || !node.isObject()) {
        return Optional.empty();
      }
      return Optional.ofNullable(MAPPER.treeToValue(node, ErrorModel.class));
    } catch (Exception ex) {
      return Optional.empty();
    }
  }
}
