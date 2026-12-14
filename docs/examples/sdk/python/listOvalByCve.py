# Prints how many Debian 12 definitions name one CVE.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
api = vf.OvalApi(vf.ApiClient(config))
res = api.list_oval_by_cve("debian", "12", "CVE-2024-6387")
print(len(res.definitions or []))
