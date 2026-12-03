// Prints how many Debian 12 definitions name one CVE.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.OvalApi;
import java.net.URI;

public class ListOvalByCve {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var defs = new OvalApi(client)
        .listOvalByCve("debian", "12", "CVE-2024-6387", null)
        .getDefinitions();
    System.out.println(defs == null ? 0 : defs.size());
  }
}
