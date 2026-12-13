curl -sS "${VULNFEED_URL:-http://127.0.0.1:8080}/v1/cves/batch" -H 'content-type: application/json' -d '{"cveIds":["CVE-2024-3400","CVE-2024-3094"]}'
