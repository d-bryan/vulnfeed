# Typed error access (vulnfeed-sdk, SPEC-002 section 4.6a). Generated from
# codegen/templates/python/problem.mustache; do not edit.
"""The HTTP status of a failed call and, when the body is a problem document, its ErrorModel."""

import json
from typing import Optional, Tuple

from vulnfeed_sdk.exceptions import ApiException
from vulnfeed_sdk.models.error_model import ErrorModel


def to_problem(e: ApiException) -> Tuple[int, Optional[ErrorModel]]:
    """Return the status and ErrorModel of a failed call, for any status, declared or not."""
    status = e.status or 0
    if isinstance(e.data, ErrorModel):
        return status, e.data
    body = e.body
    if isinstance(body, bytes):
        body = body.decode("utf-8", "replace")
    if not body:
        return status, None
    try:
        obj = json.loads(body)
    except ValueError:
        return status, None
    if not isinstance(obj, dict):
        return status, None
    try:
        return status, ErrorModel.from_dict(obj)
    except Exception:
        return status, None
