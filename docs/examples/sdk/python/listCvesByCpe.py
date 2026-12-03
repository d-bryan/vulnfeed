# Prints the first CVE ID matching PAN-OS, and the next cursor.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
api = vf.CveApi(vf.ApiClient(config))
cpe = "cpe:/a:paloaltonetworks:pan-os"
page = api.list_cves_by_cpe(cpe, limit=1)
first = page.items[0].cve_id if page.items else None
print(first, page.next_cursor)
