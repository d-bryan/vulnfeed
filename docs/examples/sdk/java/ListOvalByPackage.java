// Prints the first Debian 12 definition for openssl, and the next cursor.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.OvalApi;
import java.net.URI;

public class ListOvalByPackage {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient().setScheme(u.getScheme())
        .setHost(u.getHost()).setPort(u.getPort()).setBasePath("");
    var page = new OvalApi(client)
        .listOvalByPackage("debian", "12", "openssl", null, 5L, null);
    var items = page.getItems();
    System.out.println((items == null || items.isEmpty() ? null
        : items.get(0).getDefinitionId()) + " " + page.getNextCursor());
  }
}
