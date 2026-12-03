# Prints how many of two CVE IDs the server knows.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
ids = ["CVE-2024-3400", "CVE-2024-3094"]
req = vf.CveBatchRequest(cveIds=ids)
batch = vf.CveApi(vf.ApiClient(config)).get_cves_batch(req)
print(len(batch.cves or []))
