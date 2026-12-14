// Prints how many of two CVE IDs the server knows.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.CveApi;
import io.github.dbryan.vulnfeed.model.CveBatchRequest;
import java.net.URI;

public class GetCvesBatch {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var req = new CveBatchRequest()
        .addCveIdsItem("CVE-2024-3400")
        .addCveIdsItem("CVE-2024-3094");
    var cves = new CveApi(client).getCvesBatch(req).getCves();
    System.out.println(cves == null ? 0 : cves.size());
  }
}
