# Prints the first Debian 12 definition for openssl, and the next cursor.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
api = vf.OvalApi(vf.ApiClient(config))
page = api.list_oval_by_package("debian", "12", "openssl", limit=5)
first = page.items[0].definition_id if page.items else None
print(first, page.next_cursor)
