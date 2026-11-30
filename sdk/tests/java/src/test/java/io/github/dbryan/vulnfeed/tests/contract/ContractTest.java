package io.github.dbryan.vulnfeed.tests.contract;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.sun.net.httpserver.HttpServer;
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Problems;
import io.github.dbryan.vulnfeed.api.CpeApi;
import io.github.dbryan.vulnfeed.api.CveApi;
import io.github.dbryan.vulnfeed.api.MetaApi;
import io.github.dbryan.vulnfeed.api.MsrcApi;
import io.github.dbryan.vulnfeed.api.OvalApi;
import io.github.dbryan.vulnfeed.model.CveBatchRequest;
import io.github.dbryan.vulnfeed.model.CveDetail;
import io.github.dbryan.vulnfeed.model.ErrorModel;
import io.github.dbryan.vulnfeed.model.PageString;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.net.URI;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import org.junit.jupiter.api.Test;

/**
 * Contract tests of the Java SDK against the Prism mock of the pinned 3.1 spec
 * (capability contract-testing; add-contract-testing design D4 to D6). Run with
 * make test-contract LANG=java.
 */
class ContractTest {
  private static final String MOCK_URL =
      Optional.ofNullable(System.getenv("VULNFEED_MOCK_URL")).orElse("http://127.0.0.1:4010");
  private static final Path ADDED_FIELDS = Path.of("..", "..", "test", "contract", "added-fields");

  private static ApiClient client(String url) {
    URI u = URI.create(url);
    return new ApiClient().setScheme(u.getScheme()).setHost(u.getHost()).setPort(u.getPort()).setBasePath("");
  }

  private static final ApiClient MOCK = client(MOCK_URL);
  private static final CpeApi CPE = new CpeApi(MOCK);
  private static final CveApi CVE = new CveApi(MOCK);
  private static final MetaApi META = new MetaApi(MOCK);
  private static final MsrcApi MSRC = new MsrcApi(MOCK);
  private static final OvalApi OVAL = new OvalApi(MOCK);

  /** Calls the operation; an ApiException or decoding failure fails the test, naming the operation. */
  private static <T> T ok(String op, Call<T> call) {
    try {
      T value = call.run();
      assertNotNull(value, op + ": no decoded value");
      return value;
    } catch (ApiException e) {
      throw new AssertionError(op + ": status " + e.getCode() + ": " + e.getResponseBody(), e);
    }
  }

  @FunctionalInterface
  private interface Call<T> {
    T run() throws ApiException;
  }

  // op: health
  @Test
  void health() {
    ok("health", META::health);
  }

  // op: ready
  @Test
  void ready() {
    ok("ready", META::ready);
  }

  // op: listSources
  @Test
  void listSources() {
    ok("listSources", META::listSources);
  }

  // op: searchCpes
  // A seeded dynamic body (tests/README.md, "searchCpes uses a dynamic mock body").
  @Test
  void searchCpes() {
    ok("searchCpes", () -> CPE.searchCpes("Go Programming Language", 5L, Map.of("Prefer", "dynamic=true")));
  }

  // op: listCpeVendorProducts
  @Test
  void listCpeVendorProducts() {
    ok("listCpeVendorProducts", () -> CPE.listCpeVendorProducts(5L, null));
  }

  // op: listCpes
  @Test
  void listCpes() {
    ok("listCpes", () -> CPE.listCpes("golang", "go", 5L, null));
  }

  // op: listCveAdvisories
  @Test
  void listCveAdvisories() {
    ok("listCveAdvisories", () -> CVE.listCveAdvisories("cisco", 5L, null));
  }

  // op: getCvesBatch
  @Test
  void getCvesBatch() {
    CveBatchRequest body = new CveBatchRequest().cveIds(List.of("CVE-2024-3400", "CVE-2024-3094"));
    ok("getCvesBatch", () -> CVE.getCvesBatch(body));
  }

  // op: listCvesByCpe
  @Test
  void listCvesByCpe() {
    ok("listCvesByCpe", () -> CVE.listCvesByCpe("cpe:/a:paloaltonetworks:pan-os", 5L, null));
  }

  // op: listCveIds
  // One call; the static nextCursor is a placeholder and is never followed.
  @Test
  void listCveIds() {
    ok("listCveIds", () -> CVE.listCveIds(null, 5L, null));
  }

  // op: getCve
  @Test
  void getCve() {
    ok("getCve", () -> CVE.getCve("CVE-2024-3400"));
  }

  // op: getKbSupersedence
  @Test
  void getKbSupersedence() {
    ok("getKbSupersedence", () -> MSRC.getKbSupersedence("4503327"));
  }

  // op: getMsrcVulnerability
  @Test
  void getMsrcVulnerability() {
    ok("getMsrcVulnerability", () -> MSRC.getMsrcVulnerability("CVE-2024-38063"));
  }

  // op: listOvalAdvisories
  @Test
  void listOvalAdvisories() {
    ok("listOvalAdvisories", () -> OVAL.listOvalAdvisories("debian", "12", 5L, null));
  }

  // op: listOvalByCve
  @Test
  void listOvalByCve() {
    ok("listOvalByCve", () -> OVAL.listOvalByCve("debian", "12", "CVE-2024-6387", "x86_64"));
  }

  // op: listOvalByPackage
  @Test
  void listOvalByPackage() {
    ok("listOvalByPackage", () -> OVAL.listOvalByPackage("debian", "12", "openssl", "x86_64", 5L, null));
  }

  // op: getCve
  // scenario of contract-testing: Documented not found response
  @Test
  void getCveDocumentedNotFound() {
    ApiException e = assertThrows(ApiException.class,
        () -> CVE.getCve("CVE-2024-3400", Map.of("Prefer", "code=404")));
    assertEquals(404, Problems.status(e), "getCve: status");
    Optional<ErrorModel> model = Problems.errorModel(e);
    assertTrue(model.isPresent(), "getCve: no ErrorModel in " + e.getResponseBody());
    assertFalse(model.get().getTitle() == null || model.get().getTitle().isEmpty(), "getCve: ErrorModel without title");
  }

  /** Serves one recorded body from test/contract/added-fields (design D6). */
  private static <T> T fromStub(String name, java.util.function.Function<ApiClient, Call<T>> call) throws Exception {
    byte[] body = Files.readAllBytes(ADDED_FIELDS.resolve(name));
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
      return ok(name, call.apply(client("http://127.0.0.1:" + server.getAddress().getPort())));
    } finally {
      server.stop(0);
    }
  }

  // op: listCveIds
  // scenario of contract-testing: Added page-level field is ignored
  @Test
  void addedPageLevelFieldIsIgnored() throws Exception {
    PageString page = fromStub("list-cve-ids.json", c -> () -> new CveApi(c).listCveIds(null, null, null));
    assertEquals(List.of("CVE-2024-3094", "CVE-2024-3400"), page.getItems());
    assertEquals("Q1ZFLTIwMjQtMzQwMA", page.getNextCursor());
  }

  // op: getCve
  // scenario of contract-testing: Added item-level field is ignored
  @Test
  void addedItemLevelFieldIsIgnored() throws Exception {
    CveDetail cve = fromStub("get-cve.json", c -> () -> new CveApi(c).getCve("CVE-2024-3400"));
    assertEquals("CVE-2024-3400", cve.getCveId());
    assertEquals(1, cve.getNvd().size());
    assertEquals("CVE-2024-3400", cve.getNvd().get(0).getCveId());
  }
}
