package io.github.dbryan.vulnfeed.tests;

import static org.junit.jupiter.api.Assertions.assertEquals;

import com.sun.net.httpserver.HttpServer;
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.SpecVersion;
import io.github.dbryan.vulnfeed.api.MetaApi;
import io.github.dbryan.vulnfeed.model.SourceList;
import io.github.dbryan.vulnfeed.model.SourceStatus;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import org.junit.jupiter.api.Test;

/** Capability sdk-customization in the Java SDK (add-sdk-customization design D4, D5). */
class CustomizationTest {
  // sdk-customization: New source status
  @Test
  void unknownSourceStatusDecodesToTheUnknownValue() throws Exception {
    byte[] body = "{\"items\":[{\"source\":\"cve\",\"feed\":\"nvd\",\"enabled\":true,\"status\":\"paused\"}]}"
        .getBytes(StandardCharsets.UTF_8);
    HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    server.createContext("/", exchange -> {
      exchange.getResponseHeaders().set("Content-Type", "application/json");
      exchange.sendResponseHeaders(200, body.length);
      try (OutputStream out = exchange.getResponseBody()) {
        out.write(body);
      }
    });
    server.start();
    try {
      ApiClient client = new ApiClient().setScheme("http").setHost("127.0.0.1")
          .setPort(server.getAddress().getPort()).setBasePath("");
      SourceList list = new MetaApi(client).listSources();
      assertEquals(SourceStatus.StatusEnum.UNKNOWN_DEFAULT_OPEN_API, list.getItems().get(0).getStatus());
    } finally {
      server.stop(0);
    }
  }

  // sdk-customization: Constants after a pin
  @Test
  void specVersionConstantsAreExposed() {
    assertEquals(4, java.util.stream.Stream.of(SpecVersion.SERVER_TAG, SpecVersion.SPEC_SHA256,
        SpecVersion.SDK_VERSION, SpecVersion.GENERATOR_VERSION).filter(v -> !v.isEmpty()).count());
  }
}
