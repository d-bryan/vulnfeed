// Prints the URI of the best match for a title.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.CpeApi;
import java.net.URI;

public class SearchCpes {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var result = new CpeApi(client)
        .searchCpes("Go Programming Language", 3L);
    var matches = result.getMatches();
    System.out.println(matches == null || matches.isEmpty() ? null
        : matches.get(0).getUri());
  }
}
