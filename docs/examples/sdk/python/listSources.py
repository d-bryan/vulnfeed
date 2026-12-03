# Prints how many sources the server reports.
import os

import vulnfeed_sdk as vf

config = vf.Configuration(host=os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080"))
sources = vf.MetaApi(vf.ApiClient(config)).list_sources()
print(len(sources.items or []))
