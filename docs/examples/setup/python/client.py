# Builds the client from VULNFEED_URL (default http://127.0.0.1:8080) and checks the server answers.
import os

import vulnfeed_sdk as vf

url = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
client = vf.ApiClient(vf.Configuration(host=url))

vf.MetaApi(client).list_sources()
print(f"vulnfeed answers at {url}")
