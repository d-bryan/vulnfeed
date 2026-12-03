# Prints the first golang/go CPE URI on a page of five, and the next cursor.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
page = vf.CpeApi(vf.ApiClient(config)).list_cpes("golang", "go", limit=5)
first = page.items[0].uri if page.items else None
print(first, page.next_cursor)
