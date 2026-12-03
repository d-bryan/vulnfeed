# Prints the first CPE vendor and the next cursor.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
api = vf.CpeApi(vf.ApiClient(config))
page = api.list_cpe_vendor_products(limit=5)
first = page.items[0].vendor if page.items else None
print(first, page.next_cursor)
