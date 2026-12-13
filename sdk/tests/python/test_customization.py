"""Capability sdk-customization in the Python SDK (add-sdk-customization design D4, D5)."""
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pytest

import vulnfeed_sdk as vf
from vulnfeed_sdk.spec_version import SDK_VERSION

BODY = '{"items":[{"source":"cve","feed":"nvd","enabled":true,"status":"%s"}]}'
STATUS = ["ok"]
AGENTS = []


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):  # noqa: N802 (http.server naming)
        AGENTS.append(self.headers.get("User-Agent"))
        body = (BODY % STATUS[0]).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


@pytest.fixture(scope="module")
def meta():
    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    yield vf.MetaApi(vf.ApiClient(vf.Configuration(host=f"http://127.0.0.1:{server.server_port}")))
    server.shutdown()


# sdk-customization: Project user agent
def test_request_carries_the_project_user_agent(meta):
    STATUS[0] = "ok"
    meta.list_sources()
    assert AGENTS[-1] == f"vulnfeed-sdk-python/{SDK_VERSION}"


# sdk-customization: Generator without the option
# The Python generator has no unknown enum default case, so a status the spec
# does not list fails to decode (tests/README.md). Should a later generator add
# the option, this test fails and tests/README.md needs the update.
def test_unknown_source_status_is_rejected(meta):
    STATUS[0] = "paused"
    with pytest.raises(ValueError):
        meta.list_sources()
