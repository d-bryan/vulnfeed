// Prints the first CVE ID matching PAN-OS, and the next cursor.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.CveApi;
import java.net.URI;

public class ListCvesByCpe {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var page = new CveApi(client).listCvesByCpe(
        "cpe:/a:paloaltonetworks:pan-os", 1L, null);
    var items = page.getItems();
    var first = items == null || items.isEmpty() ? null
        : items.get(0).getCveId();
    System.out.println(first + " " + page.getNextCursor());
  }
}
