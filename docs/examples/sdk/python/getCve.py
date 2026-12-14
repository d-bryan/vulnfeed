# Prints how many NVD records the server holds for one CVE.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
cve = vf.CveApi(vf.ApiClient(config)).get_cve("CVE-2024-3400")
print(len(cve.nvd or []))
