package io.github.dbryan.vulnfeed.tests;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.sun.net.httpserver.HttpServer;
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Problems;
import io.github.dbryan.vulnfeed.api.CveApi;
import io.github.dbryan.vulnfeed.model.ErrorModel;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.Optional;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;

/** Typed error access in the Java SDK (capability sdk-generation). */
class ProblemTest {
  private static HttpServer server;
  private static CveApi api;

  @BeforeAll
  static void start() throws Exception {
    server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    server.createContext("/", exchange -> {
      String path = exchange.getRequestURI().getPath();
      int status = 502;
      String type = "text/plain";
      String body = "bad gateway";
      if (path.equals("/v1/cves/CVE-2024-0404")) {
        status = 404;
        type = "application/problem+json";
        body = "{\"title\":\"Not Found\",\"status\":404,\"detail\":\"no enabled CVE feed has CVE-2024-0404\"}";
      } else if (path.equals("/v1/cves/CVE-2024-0418")) {
        status = 418;
        type = "application/problem+json";
        body = "{\"title\":\"I'm a teapot\",\"status\":418,\"detail\":\"undeclared\"}";
      }
      byte[] bytes = body.getBytes(StandardCharsets.UTF_8);
      exchange.getResponseHeaders().set("Content-Type", type);
      exchange.sendResponseHeaders(status, bytes.length);
      try (OutputStream out = exchange.getResponseBody()) {
        out.write(bytes);
      }
    });
    server.start();
    ApiClient client = new ApiClient()
        .setScheme("http")
        .setHost("127.0.0.1")
        .setPort(server.getAddress().getPort())
        .setBasePath("");
    api = new CveApi(client);
  }

  @AfterAll
  static void stop() {
    server.stop(0);
  }

  private static ApiException failure(String cveId) {
    return assertThrows(ApiException.class, () -> api.getCve(cveId));
  }

  // op: getCve
  // sdk-generation: Declared not found
  @Test
  void declaredNotFound() {
    ApiException e = failure("CVE-2024-0404");
    Optional<ErrorModel> model = Problems.errorModel(e);
    assertEquals(404, Problems.status(e));
    assertTrue(model.isPresent());
    assertEquals("Not Found", model.get().getTitle());
    assertEquals("no enabled CVE feed has CVE-2024-0404", model.get().getDetail());
  }

  // op: getCve
  // sdk-generation: Undeclared status
  @Test
  void undeclaredStatus() {
    ApiException e = failure("CVE-2024-0418");
    assertEquals(418, Problems.status(e));
    assertEquals("I'm a teapot", Problems.errorModel(e).orElseThrow().getTitle());
  }

  // op: getCve
  // sdk-generation: Body that is not a problem
  @Test
  void bodyThatIsNotAProblem() {
    ApiException e = failure("CVE-2024-0502");
    assertEquals(502, Problems.status(e));
    assertTrue(Problems.errorModel(e).isEmpty());
  }
}
