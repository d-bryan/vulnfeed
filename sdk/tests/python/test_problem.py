"""Typed error access in the Python SDK (capability sdk-generation)."""
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pytest

from vulnfeed_sdk import ApiClient, Configuration
from vulnfeed_sdk.api.cve_api import CveApi
from vulnfeed_sdk.exceptions import ApiException
from vulnfeed_sdk.problem import to_problem

ANSWERS = {
    "/v1/cves/CVE-2024-0404": (404, "application/problem+json",
                               b'{"title":"Not Found","status":404,"detail":"no enabled CVE feed has CVE-2024-0404"}'),
    "/v1/cves/CVE-2024-0418": (418, "application/problem+json",
                               b'{"title":"I\'m a teapot","status":418,"detail":"undeclared"}'),
}


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):  # noqa: N802 (http.server naming)
        status, ctype, body = ANSWERS.get(self.path, (502, "text/plain", b"bad gateway"))
        self.send_response(status)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


@pytest.fixture(scope="module")
def api():
    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    yield CveApi(ApiClient(Configuration(host=f"http://127.0.0.1:{server.server_port}")))
    server.shutdown()


def failure(api, cve_id):
    with pytest.raises(ApiException) as caught:
        api.get_cve(cve_id)
    return caught.value


# op: getCve
# sdk-generation: Declared not found
def test_declared_not_found(api):
    status, model = to_problem(failure(api, "CVE-2024-0404"))
    assert status == 404
    assert model is not None and model.title == "Not Found"
    assert model.detail == "no enabled CVE feed has CVE-2024-0404"


# op: getCve
# sdk-generation: Undeclared status
def test_undeclared_status(api):
    status, model = to_problem(failure(api, "CVE-2024-0418"))
    assert status == 418
    assert model is not None and model.title == "I'm a teapot"


# op: getCve
# sdk-generation: Body that is not a problem
def test_body_that_is_not_a_problem(api):
    status, model = to_problem(failure(api, "CVE-2024-0502"))
    assert status == 502
    assert model is None
