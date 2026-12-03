// Builds the client from VULNFEED_URL and pings the server.
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.api.MetaApi;
import java.net.URI;

public class Client {
  public static void main(String[] args) throws Exception {
    String url = System.getenv().getOrDefault(
        "VULNFEED_URL", "http://127.0.0.1:8080");
    URI u = URI.create(url);
    ApiClient client = new ApiClient()
        .setScheme(u.getScheme())
        .setHost(u.getHost())
        .setPort(u.getPort())
        .setBasePath("");

    new MetaApi(client).listSources();
    System.out.println("vulnfeed answers at " + url);
  }
}
