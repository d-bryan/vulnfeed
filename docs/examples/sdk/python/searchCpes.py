# Prints the URI of the best match for a title.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
api = vf.CpeApi(vf.ApiClient(config))
result = api.search_cpes("Go Programming Language", limit=3)
first = result.matches[0].uri if result.matches else None
print(first)
