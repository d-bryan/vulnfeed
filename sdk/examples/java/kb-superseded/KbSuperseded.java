// Prints whether a Microsoft KB is superseded and, if so, the newest KB that
// supersedes it. Usage: java -cp <SDK class path> KbSuperseded.java <KB number>
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.api.MsrcApi;
import java.net.URI;
import java.util.List;

public class KbSuperseded {
  public static void main(String[] args) {
    if (args.length != 1) {
      System.err.println("usage: KbSuperseded <KB number, digits only>");
      System.exit(2);
    }
    String kb = args[0];
    if (!kb.matches("[0-9]+")) {
      System.out.println("invalid KB: " + kb);
      System.exit(1);
    }
    String url = System.getenv().getOrDefault("VULNFEED_URL", "http://127.0.0.1:8080");
    URI u = URI.create(url);
    ApiClient client = new ApiClient().setScheme(u.getScheme()).setHost(u.getHost()).setPort(u.getPort()).setBasePath("");
    List<String> ids = List.of();
    try {
      ids = new MsrcApi(client).getKbSupersedence(kb).getSupersededBy().getKbIds();
    } catch (ApiException e) {
      if (e.getCode() != 404) { // 404: nothing supersedes it
        System.err.println("lookup failed: " + e.getCode());
        System.exit(1);
      }
    }
    long newest = ids.stream().mapToLong(Long::parseLong).max().orElse(0);
    System.out.println(newest == 0 ? "KB" + kb + " is current" : "KB" + kb + " is superseded; newest replacement: KB" + newest);
  }
}
