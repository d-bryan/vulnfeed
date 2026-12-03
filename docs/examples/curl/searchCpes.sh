curl -sS --get "${VULNFEED_URL:-http://127.0.0.1:8080}/v1/cpes/search" --data-urlencode 'title=Go Programming Language' --data-urlencode limit=3
