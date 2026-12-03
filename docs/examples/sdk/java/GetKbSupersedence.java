// Prints how many updates supersede one KB.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.MsrcApi;
import java.net.URI;

public class GetKbSupersedence {
  public static void main(String[] args) throws Exception {
    URI u = URI.create(System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080"));
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");
    var ids = new MsrcApi(client).getKbSupersedence("4503327")
        .getSupersededBy().getKbIds();
    System.out.println(ids == null ? 0 : ids.size());
  }
}
