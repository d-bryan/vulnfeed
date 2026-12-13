# Prints how many updates supersede one KB.
import os

import vulnfeed_sdk as vf

host = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
config = vf.Configuration(host=host)
api = vf.MsrcApi(vf.ApiClient(config))
kb = api.get_kb_supersedence("4503327")
print(len(kb.superseded_by.kb_ids or []))
