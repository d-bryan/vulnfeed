// Prints the first vendor and product pair and the next cursor.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.CpeApi;
import java.net.URI;

public class ListCpeVendorProducts {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var page = new CpeApi(client).listCpeVendorProducts(5L, null);
    var items = page.getItems();
    var first = items == null || items.isEmpty() ? null
        : items.get(0).getVendor() + " "
            + items.get(0).getProduct();
    System.out.println(first + " " + page.getNextCursor());
  }
}
