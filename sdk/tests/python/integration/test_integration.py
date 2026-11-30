"""Integration tests of the Python SDK against the local fixture stack.

Every scenario of capability sdk-scenarios, and the kb-superseded example
(capability integration-testing; add-integration-testing design D6, D7).
Identifiers and values come only from test/fixtures/expected.yaml.
Run with make test-integration LANG=python.
"""
import os
import pathlib
import subprocess
import sys

import pydantic
import pytest
import yaml

import vulnfeed_sdk as vf
from vulnfeed_sdk.exceptions import ApiException
from vulnfeed_sdk.problem import to_problem

pytestmark = pytest.mark.integration

REPO = pathlib.Path(__file__).resolve().parents[3]
WANT = yaml.safe_load((REPO / "test" / "fixtures" / "expected.yaml").read_text())
FULL_URL = os.environ.get("VULNFEED_URL", "http://127.0.0.1:8080")
PARTIAL_URL = os.environ.get("VULNFEED_PARTIAL_URL", "http://127.0.0.1:8081")


def client(url):
    return vf.ApiClient(vf.Configuration(host=url))


FULL = client(FULL_URL)
PARTIAL = client(PARTIAL_URL)


def problem(status, call):
    """Fail unless the call raises with the status and a typed ErrorModel."""
    with pytest.raises(ApiException) as caught:
        call()
    got, model = to_problem(caught.value)
    assert got == status, f"status {got}, want {status}"
    assert model is not None, f"no ErrorModel in {caught.value.body!r}"
    return model


def label(s):
    return "/".join(p for p in (s.source, s.feed, s.release) if p)


def statuses(api_client):
    return {label(s): s.status for s in vf.MetaApi(api_client).list_sources().items}


def pages(fetch):
    """Follow nextCursor until it is absent, collecting every item."""
    items, cursor = [], None
    for _ in range(1000):
        page = fetch(cursor)
        items.extend(page.items or [])
        cursor = page.next_cursor
        if not cursor:
            return items
    raise AssertionError("more than 1000 pages")


# scenario: Every configured source is listed
def test_every_configured_source_is_listed():
    got = statuses(FULL)
    for item in WANT["sources"]["enabled"]:
        assert got.get(item) == "ok", f"{item}: {got.get(item)}"
    for item in WANT["sources"]["disabled"]:
        assert got.get(item) == "disabled", f"{item}: {got.get(item)}"


# scenario: Known CVE has records from its feeds
def test_known_cve_has_records_from_its_feeds():
    cve = vf.CveApi(FULL).get_cve(WANT["cve"]["known"])
    for feed in WANT["cve"]["feeds"]:
        assert getattr(cve, feed), f"feed {feed} has no record"
    for item in WANT["sources"]["disabled"]:
        if item.startswith("cve/"):
            feed = item.split("/", 1)[1]
            assert not getattr(cve, feed), f"disabled feed {feed} has records"


# scenario: Unknown CVE ID is not found
def test_unknown_cve_id_is_not_found():
    problem(404, lambda: vf.CveApi(FULL).get_cve(WANT["cve"]["unknown"]))


# scenario: Malformed CVE ID is rejected
def test_malformed_cve_id_is_rejected():
    model = problem(422, lambda: vf.CveApi(FULL).get_cve("CVE-12"))
    assert model.errors, "the ErrorModel has no errors entry"


# scenario: Batch leaves out unknown IDs
def test_batch_leaves_out_unknown_ids():
    body = vf.CveBatchRequest(cve_ids=[WANT["cve"]["known"], WANT["cve"]["unknown"]])
    batch = vf.CveApi(FULL).get_cves_batch(body)
    assert [c.cve_id for c in batch.cves] == [WANT["cve"]["known"]]


# scenario: Batch over the limit
# The Python SDK checks maxItems before sending (tests/README.md).
def test_batch_over_the_limit():
    ids = [f"CVE-2000-{1000 + i:04d}" for i in range(51)]
    with pytest.raises(pydantic.ValidationError):
        vf.CveApi(FULL).get_cves_batch(vf.CveBatchRequest(cve_ids=ids))


# scenario: Paging with a small limit
def test_paging_with_a_small_limit():
    api = vf.CveApi(FULL)

    def fetch(cursor):
        page = api.list_cve_ids(cpe=WANT["cpe"]["known"], limit=2, cursor=cursor)
        assert len(page.items or []) <= 2
        return page

    got = pages(fetch)
    assert sorted(got) == sorted(WANT["cpe"]["cveIds"])


# scenario: Title search finds the known CPE
def test_title_search_finds_the_known_cpe():
    result = vf.CpeApi(FULL).search_cpes(title=WANT["cpe"]["title"])
    assert result.matches and result.matches[0].uri == WANT["cpe"]["firstMatch"]


# scenario: Known CPE lists its CVEs
def test_known_cpe_lists_its_cves():
    api = vf.CveApi(FULL)
    got = pages(lambda cursor: api.list_cves_by_cpe(cpe=WANT["cpe"]["known"], cursor=cursor))
    assert sorted(c.cve_id for c in got) == sorted(WANT["cpe"]["cveIds"])


def definitions(api_client, release):
    api = vf.OvalApi(api_client)
    oval = WANT["oval"]
    return pages(lambda cursor: api.list_oval_by_package(oval["family"], release, oval["package"], cursor=cursor))


# scenario: Known package lists its definitions
def test_known_package_lists_its_definitions():
    got = definitions(FULL, WANT["oval"]["release"])
    assert sorted(d.definition_id for d in got) == sorted(WANT["oval"]["definitionIds"])


# scenario: Unconfigured release is not found
def test_unconfigured_release_is_not_found():
    problem(404, lambda: definitions(FULL, WANT["oval"]["unconfiguredRelease"]))


# scenario: Superseding KBs in ascending order
def test_superseding_kbs_in_ascending_order():
    s = vf.MsrcApi(FULL).get_kb_supersedence(WANT["kb"]["known"])
    assert s.superseded_by.kb_ids == WANT["kb"]["supersededBy"]


# scenario: KB prefix is rejected
def test_kb_prefix_is_rejected():
    problem(422, lambda: vf.MsrcApi(FULL).get_kb_supersedence("KB" + WANT["kb"]["known"]))


# scenario: Current KB has no supersedence
def test_current_kb_has_no_supersedence():
    problem(404, lambda: vf.MsrcApi(FULL).get_kb_supersedence(WANT["kb"]["current"]))


# scenario: Known CVE lists fixing KBs
def test_known_cve_lists_fixing_kbs():
    v = vf.MsrcApi(FULL).get_msrc_vulnerability(WANT["msrc"]["cve"])
    products = [p for p in v.products if p.name == WANT["msrc"]["product"]]
    assert products, f"no product {WANT['msrc']['product']}"
    assert any(kb.article == WANT["msrc"]["article"] for kb in products[0].kbs)


# scenario: Raw response exposes status and content type
def test_raw_response_exposes_status_and_content_type():
    raw = vf.MetaApi(FULL).list_sources_with_http_info()
    headers = {k.lower(): v for k, v in (raw.headers or {}).items()}
    assert raw.status_code == 200
    assert headers.get("content-type", "").split(";")[0].strip() == "application/json"


# scenario: Partial server reports OVAL never loaded
def test_partial_server_reports_oval_never_loaded():
    release = "/".join(("oval", WANT["oval"]["family"], WANT["oval"]["release"]))
    assert statuses(PARTIAL).get(release) == "never-loaded"


# scenario: OVAL query before load is empty
def test_oval_query_before_load_is_empty():
    oval = WANT["oval"]
    page = vf.OvalApi(PARTIAL).list_oval_by_package(oval["family"], oval["release"], oval["package"])
    assert not page.items and not page.next_cursor


def example(arg):
    script = REPO / "examples" / "python" / "kb-superseded" / "kb_superseded.py"
    done = subprocess.run([sys.executable, str(script), arg], capture_output=True, text=True,
                          env={**os.environ, "VULNFEED_URL": FULL_URL}, check=False)
    return done.stdout.strip(), done.returncode


# sdk-examples: Superseded KB
def test_example_superseded_kb():
    kb = WANT["kb"]["known"]
    newest = max(WANT["kb"]["supersededBy"], key=int)
    assert example(kb) == (f"KB{kb} is superseded; newest replacement: KB{newest}", 0)


# sdk-examples: Current KB
def test_example_current_kb():
    kb = WANT["kb"]["current"]
    assert example(kb) == (f"KB{kb} is current", 0)


# sdk-examples: Invalid KB argument
def test_example_invalid_kb_argument():
    assert example("KBabc") == ("invalid KB: KBabc", 1)
