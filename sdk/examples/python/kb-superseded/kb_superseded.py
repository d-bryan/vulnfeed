"""Print whether a Microsoft KB is superseded and, if so, the newest KB that
supersedes it. Usage: python kb_superseded.py <KB number>"""
import os
import sys

import vulnfeed_sdk as vf
from vulnfeed_sdk.exceptions import ApiException


def main(argv):
    if len(argv) != 2:
        print("usage: kb_superseded.py <KB number, digits only>", file=sys.stderr)
        return 2
    kb = argv[1]
    if not kb.isascii() or not kb.isdigit():
        print(f"invalid KB: {kb}")
        return 1
    config = vf.Configuration(host=os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080"))
    try:
        ids = vf.MsrcApi(vf.ApiClient(config)).get_kb_supersedence(kb).superseded_by.kb_ids
    except ApiException as e:
        if e.status != 404:  # 404: nothing supersedes it
            print(f"lookup failed: {e.status} {e.reason}", file=sys.stderr)
            return 1
        ids = []
    if not ids:
        print(f"KB{kb} is current")
    else:
        print(f"KB{kb} is superseded; newest replacement: KB{max(ids, key=int)}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
