// Prints how many sources the server reports.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.MetaApi;
import java.net.URI;

public class ListSources {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var items = new MetaApi(client).listSources().getItems();
    System.out.println(items == null ? 0 : items.size());
  }
}
