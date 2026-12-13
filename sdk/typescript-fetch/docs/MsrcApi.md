# MsrcApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getKbSupersedence**](MsrcApi.md#getkbsupersedence) | **GET** /v1/msrc/kbs/{kbId}/supersedence | Get the updates that supersede a KB |
| [**getMsrcVulnerability**](MsrcApi.md#getmsrcvulnerability) | **GET** /v1/msrc/vulnerabilities/{cveId} | Get a Microsoft vulnerability |



## getKbSupersedence

> KbSupersedence getKbSupersedence(kbId)

Get the updates that supersede a KB

Returns every KB that supersedes kbId, directly or through others. A KB with no supersedence entry, such as a current update, answers 404.

### Example

```ts
import {
  Configuration,
  MsrcApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { GetKbSupersedenceRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new MsrcApi();

  const body = {
    // string | The KB number, 5 to 8 digits, without a KB prefix.
    kbId: 4503327,
  } satisfies GetKbSupersedenceRequest;

  try {
    const data = await api.getKbSupersedence(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **kbId** | `string` | The KB number, 5 to 8 digits, without a KB prefix. | [Defaults to `undefined`] |

### Return type

[**KbSupersedence**](KbSupersedence.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## getMsrcVulnerability

> MsrcVulnerability getMsrcVulnerability(cveId)

Get a Microsoft vulnerability

Returns Microsoft\&#39;s record of a CVE from the Security Update Guide, through windows-vuln-feed: its products, each with the KBs that fix it, and its revisions. Values are as published; text fields may hold HTML.

### Example

```ts
import {
  Configuration,
  MsrcApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { GetMsrcVulnerabilityRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new MsrcApi();

  const body = {
    // string | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
    cveId: CVE-2024-38063,
  } satisfies GetMsrcVulnerabilityRequest;

  try {
    const data = await api.getMsrcVulnerability(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **cveId** | `string` | The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | [Defaults to `undefined`] |

### Return type

[**MsrcVulnerability**](MsrcVulnerability.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

