# Prints the first Cisco advisory ID on a page of five, and the next cursor.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
page = vf.CveApi(vf.ApiClient(config)).list_cve_advisories("cisco", limit=5)
first = page.items[0].advisory_id if page.items else None
print(first, page.next_cursor)
