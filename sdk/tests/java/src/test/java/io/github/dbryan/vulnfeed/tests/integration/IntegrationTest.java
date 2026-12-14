package io.github.dbryan.vulnfeed.tests.integration;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.junit.jupiter.api.Assertions.fail;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.dataformat.yaml.YAMLFactory;
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Problems;
import io.github.dbryan.vulnfeed.api.CpeApi;
import io.github.dbryan.vulnfeed.api.CveApi;
import io.github.dbryan.vulnfeed.api.MetaApi;
import io.github.dbryan.vulnfeed.api.MsrcApi;
import io.github.dbryan.vulnfeed.api.OvalApi;
import io.github.dbryan.vulnfeed.model.CpeSearchResult;
import io.github.dbryan.vulnfeed.model.CveBatch;
import io.github.dbryan.vulnfeed.model.CveBatchRequest;
import io.github.dbryan.vulnfeed.model.CveDetail;
import io.github.dbryan.vulnfeed.model.ErrorModel;
import io.github.dbryan.vulnfeed.model.MsrcProduct;
import io.github.dbryan.vulnfeed.model.MsrcVulnerability;
import io.github.dbryan.vulnfeed.model.PageCveDetail;
import io.github.dbryan.vulnfeed.model.PageOvalDefinition;
import io.github.dbryan.vulnfeed.model.PageString;
import io.github.dbryan.vulnfeed.model.SourceList;
import io.github.dbryan.vulnfeed.model.SourceStatus;
import java.io.IOException;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import java.util.Optional;
import java.util.function.Function;
import java.util.stream.Collectors;
import java.util.stream.IntStream;
import java.util.stream.Stream;
import org.junit.jupiter.api.Test;

/**
 * Integration tests of the Java SDK against the local fixture stack: every scenario
 * of capability sdk-scenarios, and the kb-superseded example (capability
 * integration-testing; add-integration-testing design D6, D7). Identifiers and
 * values come only from test/fixtures/expected.yaml. Run with make
 * test-integration LANG=java.
 */
class IntegrationTest {
  private static final Path REPO = Path.of("..", "..").toAbsolutePath().normalize();
  private static final JsonNode WANT = load();
  private static final String FULL_URL = env("VULNFEED_URL", "http://127.0.0.1:8080");
  private static final ApiClient FULL = client(FULL_URL);
  private static final ApiClient PARTIAL = client(env("VULNFEED_PARTIAL_URL", "http://127.0.0.1:8081"));

  private static String env(String name, String fallback) {
    return Optional.ofNullable(System.getenv(name)).filter(v -> !v.isEmpty()).orElse(fallback);
  }

  private static JsonNode load() {
    try {
      return new ObjectMapper(new YAMLFactory()).readTree(REPO.resolve("test/fixtures/expected.yaml").toFile());
    } catch (IOException e) {
      throw new IllegalStateException(e);
    }
  }

  private static ApiClient client(String url) {
    URI u = URI.create(url);
    return new ApiClient().setScheme(u.getScheme()).setHost(u.getHost()).setPort(u.getPort()).setBasePath("");
  }

  private static String want(String section, String key) {
    return WANT.get(section).get(key).asText();
  }

  private static List<String> wantList(String section, String key) {
    List<String> out = new ArrayList<>();
    WANT.get(section).get(key).forEach(n -> out.add(n.asText()));
    return out;
  }

  @FunctionalInterface
  private interface Call {
    void run() throws ApiException;
  }

  /** Fails unless the call throws with the status and a typed ErrorModel. */
  private static ErrorModel problem(int status, Call call) {
    ApiException e = assertThrows(ApiException.class, call::run);
    assertEquals(status, Problems.status(e), "status");
    return Problems.errorModel(e).orElseThrow(() -> new AssertionError("no ErrorModel in " + e.getResponseBody()));
  }

  private static String label(SourceStatus s) {
    return Stream.of(s.getSource(), s.getFeed(), s.getRelease())
        .filter(p -> p != null && !p.isEmpty()).collect(Collectors.joining("/"));
  }

  private static Map<String, String> statuses(ApiClient c) throws ApiException {
    Map<String, String> out = new HashMap<>();
    for (SourceStatus s : new MetaApi(c).listSources().getItems()) {
      out.put(label(s), s.getStatus().getValue());
    }
    return out;
  }

  private static List<String> sorted(List<String> l) {
    return l.stream().sorted().toList();
  }

  // scenario: Every configured source is listed
  @Test
  void everyConfiguredSourceIsListed() throws ApiException {
    Map<String, String> got = statuses(FULL);
    wantList("sources", "enabled").forEach(i -> assertEquals("ok", got.get(i), i));
    wantList("sources", "disabled").forEach(i -> assertEquals("disabled", got.get(i), i));
  }

  // scenario: Known CVE has records from its feeds
  @Test
  void knownCveHasRecordsFromItsFeeds() throws ApiException {
    CveDetail cve = new CveApi(FULL).getCve(want("cve", "known"));
    Map<String, Function<CveDetail, List<?>>> feeds = Map.of(
        "nvd", CveDetail::getNvd, "vulncheck", CveDetail::getVulncheck, "euvd", CveDetail::getEuvd,
        "cisco", CveDetail::getCisco, "paloalto", CveDetail::getPaloalto, "mitre", CveDetail::getMitre,
        "fortinet", CveDetail::getFortinet, "jvn", CveDetail::getJvn);
    for (String feed : wantList("cve", "feeds")) {
      List<?> records = feeds.get(feed).apply(cve);
      assertTrue(records != null && !records.isEmpty(), "feed " + feed + " has no record");
    }
    for (String item : wantList("sources", "disabled")) {
      if (item.startsWith("cve/")) {
        List<?> records = feeds.get(item.substring(4)).apply(cve);
        assertTrue(records == null || records.isEmpty(), "disabled feed " + item + " has records");
      }
    }
  }

  // scenario: Unknown CVE ID is not found
  @Test
  void unknownCveIdIsNotFound() {
    problem(404, () -> new CveApi(FULL).getCve(want("cve", "unknown")));
  }

  // scenario: Malformed CVE ID is rejected
  @Test
  void malformedCveIdIsRejected() {
    ErrorModel model = problem(422, () -> new CveApi(FULL).getCve("CVE-12"));
    assertFalse(model.getErrors() == null || model.getErrors().isEmpty(), "no errors entry");
  }

  // scenario: Batch leaves out unknown IDs
  @Test
  void batchLeavesOutUnknownIds() throws ApiException {
    CveBatch batch = new CveApi(FULL).getCvesBatch(
        new CveBatchRequest().cveIds(List.of(want("cve", "known"), want("cve", "unknown"))));
    assertEquals(List.of(want("cve", "known")), batch.getCves().stream().map(CveDetail::getCveId).toList());
  }

  // scenario: Batch over the limit
  @Test
  void batchOverTheLimit() {
    List<String> ids = IntStream.range(0, 51).mapToObj(i -> String.format("CVE-2000-%04d", 1000 + i)).toList();
    problem(422, () -> new CveApi(FULL).getCvesBatch(new CveBatchRequest().cveIds(ids)));
  }

  // scenario: Paging with a small limit
  @Test
  void pagingWithASmallLimit() throws ApiException {
    List<String> got = new ArrayList<>();
    String cursor = null;
    for (int pages = 0; pages < 1000; pages++) {
      PageString page = new CveApi(FULL).listCveIds(want("cpe", "known"), 2L, cursor);
      assertTrue(page.getItems().size() <= 2, "a page over the limit");
      got.addAll(page.getItems());
      cursor = page.getNextCursor();
      if (cursor == null) {
        break;
      }
    }
    assertNull(cursor, "more than 1000 pages");
    assertEquals(sorted(wantList("cpe", "cveIds")), sorted(got));
  }

  // scenario: Title search finds the known CPE
  @Test
  void titleSearchFindsTheKnownCpe() throws ApiException {
    CpeSearchResult result = new CpeApi(FULL).searchCpes(want("cpe", "title"), null);
    assertFalse(result.getMatches() == null || result.getMatches().isEmpty(), "no match");
    assertEquals(want("cpe", "firstMatch"), result.getMatches().get(0).getUri());
  }

  // scenario: Known CPE lists its CVEs
  @Test
  void knownCpeListsItsCves() throws ApiException {
    List<String> got = new ArrayList<>();
    String cursor = null;
    do {
      PageCveDetail page = new CveApi(FULL).listCvesByCpe(want("cpe", "known"), null, cursor);
      page.getItems().forEach(c -> got.add(c.getCveId()));
      cursor = page.getNextCursor();
    } while (cursor != null);
    assertEquals(sorted(wantList("cpe", "cveIds")), sorted(got));
  }

  private static List<String> definitions(ApiClient c, String release) throws ApiException {
    List<String> got = new ArrayList<>();
    String cursor = null;
    do {
      PageOvalDefinition page = new OvalApi(c).listOvalByPackage(
          want("oval", "family"), release, want("oval", "package"), null, null, cursor);
      if (page.getItems() != null) {
        page.getItems().forEach(d -> got.add(d.getDefinitionId()));
      }
      cursor = page.getNextCursor();
    } while (cursor != null);
    return got;
  }

  // scenario: Known package lists its definitions
  @Test
  void knownPackageListsItsDefinitions() throws ApiException {
    assertEquals(sorted(wantList("oval", "definitionIds")), sorted(definitions(FULL, want("oval", "release"))));
  }

  // scenario: Unconfigured release is not found
  @Test
  void unconfiguredReleaseIsNotFound() {
    problem(404, () -> definitions(FULL, want("oval", "unconfiguredRelease")));
  }

  // scenario: Superseding KBs in ascending order
  @Test
  void supersedingKbsInAscendingOrder() throws ApiException {
    assertEquals(wantList("kb", "supersededBy"),
        new MsrcApi(FULL).getKbSupersedence(want("kb", "known")).getSupersededBy().getKbIds());
  }

  // scenario: KB prefix is rejected
  @Test
  void kbPrefixIsRejected() {
    problem(422, () -> new MsrcApi(FULL).getKbSupersedence("KB" + want("kb", "known")));
  }

  // scenario: Current KB has no supersedence
  @Test
  void currentKbHasNoSupersedence() {
    problem(404, () -> new MsrcApi(FULL).getKbSupersedence(want("kb", "current")));
  }

  // scenario: Known CVE lists fixing KBs
  @Test
  void knownCveListsFixingKbs() throws ApiException {
    MsrcVulnerability v = new MsrcApi(FULL).getMsrcVulnerability(want("msrc", "cve"));
    MsrcProduct product = v.getProducts().stream()
        .filter(p -> Objects.equals(p.getName(), want("msrc", "product"))).findFirst()
        .orElseThrow(() -> new AssertionError("no product " + want("msrc", "product")));
    assertTrue(product.getKbs().stream().anyMatch(kb -> want("msrc", "article").equals(kb.getArticle())),
        "no KB " + want("msrc", "article"));
  }

  // scenario: Raw response exposes status and content type
  @Test
  void rawResponseExposesStatusAndContentType() throws ApiException {
    ApiResponse<SourceList> raw = new MetaApi(FULL).listSourcesWithHttpInfo();
    String type = raw.getHeaders().entrySet().stream()
        .filter(e -> e.getKey().equalsIgnoreCase("content-type")).findFirst()
        .map(e -> e.getValue().get(0)).orElse("");
    assertEquals(200, raw.getStatusCode());
    assertEquals("application/json", type.split(";")[0].trim());
  }

  // scenario: Partial server reports OVAL never loaded
  @Test
  void partialServerReportsOvalNeverLoaded() throws ApiException {
    String release = "oval/" + want("oval", "family") + "/" + want("oval", "release");
    assertEquals("never-loaded", statuses(PARTIAL).get(release));
  }

  // scenario: OVAL query before load is empty
  @Test
  void ovalQueryBeforeLoadIsEmpty() throws ApiException {
    PageOvalDefinition page = new OvalApi(PARTIAL).listOvalByPackage(
        want("oval", "family"), want("oval", "release"), want("oval", "package"), null, null, null);
    assertTrue(page.getItems() == null || page.getItems().isEmpty(), "items");
    assertNull(page.getNextCursor(), "nextCursor");
  }

  /** Runs the example as a single-file program on this JVM's class path. */
  private static String[] example(String arg) throws Exception {
    String java = Path.of(System.getProperty("java.home"), "bin", "java").toString();
    Process p = new ProcessBuilder(java, "-cp", System.getProperty("java.class.path"),
        REPO.resolve("examples/java/kb-superseded/KbSuperseded.java").toString(), arg)
        .redirectError(ProcessBuilder.Redirect.INHERIT).start();
    String out = new String(p.getInputStream().readAllBytes(), StandardCharsets.UTF_8).trim();
    return new String[] {out, String.valueOf(p.waitFor())};
  }

  // sdk-examples: Superseded KB
  @Test
  void exampleSupersededKb() throws Exception {
    String kb = want("kb", "known");
    String newest = wantList("kb", "supersededBy").stream().max((a, b) -> Long.compare(Long.parseLong(a), Long.parseLong(b))).orElseThrow();
    String[] got = example(kb);
    assertEquals("KB" + kb + " is superseded; newest replacement: KB" + newest, got[0]);
    assertEquals("0", got[1]);
  }

  // sdk-examples: Current KB
  @Test
  void exampleCurrentKb() throws Exception {
    String kb = want("kb", "current");
    String[] got = example(kb);
    assertEquals("KB" + kb + " is current", got[0]);
    assertEquals("0", got[1]);
  }

  // sdk-examples: Invalid KB argument
  @Test
  void exampleInvalidKbArgument() throws Exception {
    String[] got = example("KBabc");
    assertEquals("invalid KB: KBabc", got[0]);
    assertEquals("1", got[1]);
  }

  static {
    if (!REPO.resolve("test/fixtures/expected.yaml").toFile().exists()) {
      fail("test/fixtures/expected.yaml is missing");
    }
  }
}
