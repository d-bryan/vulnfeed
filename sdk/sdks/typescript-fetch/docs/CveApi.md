# CveApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getCve**](CveApi.md#getcve) | **GET** /v1/cves/{cveId} | Get a CVE |
| [**getCvesBatch**](CveApi.md#getcvesbatch) | **POST** /v1/cves/batch | Get CVEs in a batch |
| [**listCveAdvisories**](CveApi.md#listcveadvisories) | **GET** /v1/cves/advisories/{feed} | List a feed\&#39;s advisory-to-CVE mappings |
| [**listCveIds**](CveApi.md#listcveids) | **GET** /v1/cves/ids | List CVE IDs |
| [**listCvesByCpe**](CveApi.md#listcvesbycpe) | **GET** /v1/cves/by-cpe | List CVEs matching a CPE |



## getCve

> CveDetail getCve(cveId)

Get a CVE

Returns what each CVE feed says about the CVE, one array per feed, as each feed states it. A feed with no record for the CVE, or disabled in configuration, has an empty array.

### Example

```ts
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { GetCveRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CveApi();

  const body = {
    // string | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
    cveId: CVE-2024-3400,
  } satisfies GetCveRequest;

  try {
    const data = await api.getCve(body);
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

[**CveDetail**](CveDetail.md)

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


## getCvesBatch

> CveBatch getCvesBatch(cveBatchRequest)

Get CVEs in a batch

Returns the known CVEs among 1 to 50 IDs, in the order the IDs were first given. Unknown IDs are left out; a repeated ID is answered once.

### Example

```ts
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { GetCvesBatchRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CveApi();

  const body = {
    // CveBatchRequest
    cveBatchRequest: ...,
  } satisfies GetCvesBatchRequest;

  try {
    const data = await api.getCvesBatch(body);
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
| **cveBatchRequest** | [CveBatchRequest](CveBatchRequest.md) |  | |

### Return type

[**CveBatch**](CveBatch.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **400** | Bad Request |  -  |
| **408** | Request Timeout |  -  |
| **413** | Request Entity Too Large |  -  |
| **415** | Unsupported Media Type |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listCveAdvisories

> PageAdvisoryCves listCveAdvisories(feed, limit, cursor)

List a feed\&#39;s advisory-to-CVE mappings

Pages the advisories of one advisory feed, ordered by advisory ID, each with the CVEs it covers. An advisory that names no CVE is left out. A feed disabled in configuration answers an empty page.

### Example

```ts
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListCveAdvisoriesRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CveApi();

  const body = {
    // string | The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404.
    feed: cisco,
    // number | Items per page, 1 to 25. Defaults to 25. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListCveAdvisoriesRequest;

  try {
    const data = await api.listCveAdvisories(body);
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
| **feed** | `string` | The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404. | [Defaults to `undefined`] |
| **limit** | `number` | Items per page, 1 to 25. Defaults to 25. | [Optional] [Defaults to `25`] |
| **cursor** | `string` | The nextCursor of the previous page. Omit it for the first page. | [Optional] [Defaults to `undefined`] |

### Return type

[**PageAdvisoryCves**](PageAdvisoryCves.md)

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


## listCveIds

> PageString listCveIds(cpe, limit, cursor)

List CVE IDs

Pages the IDs of every CVE that an enabled CVE feed has, or with cpe only those matching that CPE, in numeric order: by year, then by number. Only IDs of the form CVE-YYYY-NNNN... are listed. Follow nextCursor until it is absent to list them all.

### Example

```ts
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListCveIdsRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CveApi();

  const body = {
    // string | Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. (optional)
    cpe: cpe_example,
    // number | Items per page, 1 to 50. Defaults to 50. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListCveIdsRequest;

  try {
    const data = await api.listCveIds(body);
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
| **cpe** | `string` | Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | [Optional] [Defaults to `undefined`] |
| **limit** | `number` | Items per page, 1 to 50. Defaults to 50. | [Optional] [Defaults to `50`] |
| **cursor** | `string` | The nextCursor of the previous page. Omit it for the first page. | [Optional] [Defaults to `undefined`] |

### Return type

[**PageString**](PageString.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listCvesByCpe

> PageCveDetail listCvesByCpe(cpe, limit, cursor)

List CVEs matching a CPE

Pages the details of the CVEs matching a CPE, in the same order as listCveIds with that cpe. Each detail keeps only the records that match the CPE.

### Example

```ts
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListCvesByCpeRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CveApi();

  const body = {
    // string | A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version.
    cpe: cpe_example,
    // number | Items per page, 1 to 25. Defaults to 25. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListCvesByCpeRequest;

  try {
    const data = await api.listCvesByCpe(body);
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
| **cpe** | `string` | A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | [Defaults to `undefined`] |
| **limit** | `number` | Items per page, 1 to 25. Defaults to 25. | [Optional] [Defaults to `25`] |
| **cursor** | `string` | The nextCursor of the previous page. Omit it for the first page. | [Optional] [Defaults to `undefined`] |

### Return type

[**PageCveDetail**](PageCveDetail.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

