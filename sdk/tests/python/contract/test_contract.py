"""Contract tests of the Python SDK against the Prism mock of the pinned 3.1 spec.

Capability contract-testing; add-contract-testing design D4 to D6.
Run with make test-contract LANG=python.
"""
import os
import pathlib
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pytest

import vulnfeed_sdk as vf
from vulnfeed_sdk.exceptions import ApiException
from vulnfeed_sdk.problem import to_problem

pytestmark = pytest.mark.contract

MOCK_URL = os.environ.get("VULNFEED_MOCK_URL", "http://127.0.0.1:4010")
ADDED_FIELDS = pathlib.Path(__file__).resolve().parents[3] / "test" / "contract" / "added-fields"


def client(url=MOCK_URL):
    return vf.ApiClient(vf.Configuration(host=url))


@pytest.fixture(scope="module")
def apis():
    c = client()
    return {
        "cpe": vf.CpeApi(c),
        "cve": vf.CveApi(c),
        "meta": vf.MetaApi(c),
        "msrc": vf.MsrcApi(c),
        "oval": vf.OvalApi(c),
    }


def ok(op, value, documented):
    """Fail naming the operation unless the call returned the documented type."""
    assert isinstance(value, documented), f"{op}: got {type(value).__name__}, want {documented.__name__}"
    return value


# op: health
def test_contract_health(apis):
    ok("health", apis["meta"].health(), vf.HealthStatus)


# op: ready
def test_contract_ready(apis):
    ok("ready", apis["meta"].ready(), vf.ReadyStatus)


# op: listSources
def test_contract_list_sources(apis):
    ok("listSources", apis["meta"].list_sources(), vf.SourceList)


# op: searchCpes
# A seeded dynamic body (tests/README.md, "searchCpes uses a dynamic mock body").
def test_contract_search_cpes(apis):
    v = apis["cpe"].search_cpes(title="Go Programming Language", limit=5, _headers={"Prefer": "dynamic=true"})
    ok("searchCpes", v, vf.CpeSearchResult)


# op: listCpeVendorProducts
def test_contract_list_cpe_vendor_products(apis):
    ok("listCpeVendorProducts", apis["cpe"].list_cpe_vendor_products(limit=5), vf.PageCpeVendorProduct)


# op: listCpes
def test_contract_list_cpes(apis):
    ok("listCpes", apis["cpe"].list_cpes("golang", "go", limit=5), vf.PageCpeEntry)


# op: listCveAdvisories
def test_contract_list_cve_advisories(apis):
    ok("listCveAdvisories", apis["cve"].list_cve_advisories("cisco", limit=5), vf.PageAdvisoryCves)


# op: getCvesBatch
def test_contract_get_cves_batch(apis):
    body = vf.CveBatchRequest(cve_ids=["CVE-2024-3400", "CVE-2024-3094"])
    ok("getCvesBatch", apis["cve"].get_cves_batch(body), vf.CveBatch)


# op: listCvesByCpe
def test_contract_list_cves_by_cpe(apis):
    ok("listCvesByCpe", apis["cve"].list_cves_by_cpe(cpe="cpe:/a:paloaltonetworks:pan-os", limit=5), vf.PageCveDetail)


# op: listCveIds
# One call; the static nextCursor is a placeholder and is never followed.
def test_contract_list_cve_ids(apis):
    ok("listCveIds", apis["cve"].list_cve_ids(limit=5), vf.PageString)


# op: getCve
def test_contract_get_cve(apis):
    ok("getCve", apis["cve"].get_cve("CVE-2024-3400"), vf.CveDetail)


# op: getKbSupersedence
def test_contract_get_kb_supersedence(apis):
    ok("getKbSupersedence", apis["msrc"].get_kb_supersedence("4503327"), vf.KbSupersedence)


# op: getMsrcVulnerability
def test_contract_get_msrc_vulnerability(apis):
    ok("getMsrcVulnerability", apis["msrc"].get_msrc_vulnerability("CVE-2024-38063"), vf.MsrcVulnerability)


# op: listOvalAdvisories
def test_contract_list_oval_advisories(apis):
    ok("listOvalAdvisories", apis["oval"].list_oval_advisories("debian", "12", limit=5), vf.PageOvalAdvisoryCves)


# op: listOvalByCve
def test_contract_list_oval_by_cve(apis):
    ok("listOvalByCve", apis["oval"].list_oval_by_cve("debian", "12", "CVE-2024-6387", arch="x86_64"), vf.OvalDefinitions)


# op: listOvalByPackage
def test_contract_list_oval_by_package(apis):
    v = apis["oval"].list_oval_by_package("debian", "12", "openssl", arch="x86_64", limit=5)
    ok("listOvalByPackage", v, vf.PageOvalDefinition)


# op: getCve
# scenario of contract-testing: Documented not found response
def test_contract_get_cve_documented_not_found(apis):
    # The SDK accepts only application/json; the mock serves the documented 404
    # as application/problem+json only when the request also accepts that.
    headers = {"Prefer": "code=404", "Accept": "application/json, application/problem+json"}
    with pytest.raises(ApiException) as caught:
        apis["cve"].get_cve("CVE-2024-3400", _headers=headers)
    status, model = to_problem(caught.value)
    assert status == 404, f"getCve: status {status}, want 404"
    assert model is not None and model.title, f"getCve: no titled ErrorModel in {caught.value.body!r}"


@pytest.fixture
def stub():
    """Serve one recorded body from test/contract/added-fields (design D6)."""
    servers = []

    def serve(name):
        body = (ADDED_FIELDS / name).read_bytes()

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):  # noqa: N802 (http.server naming)
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, *args):
                pass

        server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        servers.append(server)
        return client(f"http://127.0.0.1:{server.server_port}")

    yield serve
    for server in servers:
        server.shutdown()


# op: listCveIds
# scenario of contract-testing: Added page-level field is ignored
def test_added_page_level_field_is_ignored(stub):
    page = ok("listCveIds", vf.CveApi(stub("list-cve-ids.json")).list_cve_ids(), vf.PageString)
    assert page.items == ["CVE-2024-3094", "CVE-2024-3400"]
    assert page.next_cursor == "Q1ZFLTIwMjQtMzQwMA"


# op: getCve
# scenario of contract-testing: Added item-level field is ignored
def test_added_item_level_field_is_ignored(stub):
    cve = ok("getCve", vf.CveApi(stub("get-cve.json")).get_cve("CVE-2024-3400"), vf.CveDetail)
    assert cve.cve_id == "CVE-2024-3400"
    assert len(cve.nvd) == 1 and cve.nvd[0].cve_id == "CVE-2024-3400"
