// Prints the first golang/go CPE URI and the next cursor.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.CpeApi;
import java.net.URI;

public class ListCpes {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var page = new CpeApi(client)
        .listCpes("golang", "go", 5L, null);
    var items = page.getItems();
    var first = items == null || items.isEmpty() ? null
        : items.get(0).getUri();
    System.out.println(first + " " + page.getNextCursor());
  }
}
