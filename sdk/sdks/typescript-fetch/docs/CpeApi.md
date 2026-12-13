# CpeApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**listCpeVendorProducts**](CpeApi.md#listcpevendorproducts) | **GET** /v1/cpes/vendor-products | List CPE vendor/product pairs |
| [**listCpes**](CpeApi.md#listcpes) | **GET** /v1/cpes/{vendor}/{product} | List the CPEs of a vendor/product pair |
| [**searchCpes**](CpeApi.md#searchcpes) | **GET** /v1/cpes/search | Search CPEs by title |



## listCpeVendorProducts

> PageCpeVendorProduct listCpeVendorProducts(limit, cursor)

List CPE vendor/product pairs

Pages every vendor/product pair with a CPE, current or deprecated, in an enabled CPE feed, by vendor and then product in byte order. Follow nextCursor until it is absent to list them all.

### Example

```ts
import {
  Configuration,
  CpeApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListCpeVendorProductsRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CpeApi();

  const body = {
    // number | Items per page, 1 to 50. Defaults to 50. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListCpeVendorProductsRequest;

  try {
    const data = await api.listCpeVendorProducts(body);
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
| **limit** | `number` | Items per page, 1 to 50. Defaults to 50. | [Optional] [Defaults to `50`] |
| **cursor** | `string` | The nextCursor of the previous page. Omit it for the first page. | [Optional] [Defaults to `undefined`] |

### Return type

[**PageCpeVendorProduct**](PageCpeVendorProduct.md)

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


## listCpes

> PageCpeEntry listCpes(vendor, product, limit, cursor)

List the CPEs of a vendor/product pair

Pages the CPEs of enabled CPE feeds whose vendor and product equal the path values exactly, by uri in byte order, current before deprecated. A pair with no such CPE answers an empty page.

### Example

```ts
import {
  Configuration,
  CpeApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListCpesRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CpeApi();

  const body = {
    // string | The vendor, exactly as listCpeVendorProducts returns it.
    vendor: golang,
    // string | The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards.
    product: go,
    // number | Items per page, 1 to 50. Defaults to 50. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListCpesRequest;

  try {
    const data = await api.listCpes(body);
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
| **vendor** | `string` | The vendor, exactly as listCpeVendorProducts returns it. | [Defaults to `undefined`] |
| **product** | `string` | The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards. | [Defaults to `undefined`] |
| **limit** | `number` | Items per page, 1 to 50. Defaults to 50. | [Optional] [Defaults to `50`] |
| **cursor** | `string` | The nextCursor of the previous page. Omit it for the first page. | [Optional] [Defaults to `undefined`] |

### Return type

[**PageCpeEntry**](PageCpeEntry.md)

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


## searchCpes

> CpeSearchResult searchCpes(title, limit)

Search CPEs by title

Returns the CPEs of the enabled-feed titles most similar to title by Jaro similarity, at most limit, by score descending, then title, then uri. Each title\&#39;s CPEs come together. Not paged.

### Example

```ts
import {
  Configuration,
  CpeApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { SearchCpesRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CpeApi();

  const body = {
    // string | The title to match, 1 to 128 characters.
    title: Go Programming Language,
    // number | At most this many matches, 1 to 50. Defaults to 50. (optional)
    limit: 789,
  } satisfies SearchCpesRequest;

  try {
    const data = await api.searchCpes(body);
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
| **title** | `string` | The title to match, 1 to 128 characters. | [Defaults to `undefined`] |
| **limit** | `number` | At most this many matches, 1 to 50. Defaults to 50. | [Optional] [Defaults to `50`] |

### Return type

[**CpeSearchResult**](CpeSearchResult.md)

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

