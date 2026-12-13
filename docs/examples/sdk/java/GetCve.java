// Prints how many NVD records the server holds for one CVE.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.CveApi;
import java.net.URI;

public class GetCve {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var nvd = new CveApi(client).getCve("CVE-2024-3400").getNvd();
    System.out.println(nvd == null ? 0 : nvd.size());
  }
}
