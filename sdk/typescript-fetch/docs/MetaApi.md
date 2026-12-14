# MetaApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**listSources**](MetaApi.md#listsources) | **GET** /v1/sources | List sources |



## listSources

> SourceList listSources()

List sources

Returns the status of every configured source, feed and release. States are derived when read; data is refreshed only by running ingest.

### Example

```ts
import {
  Configuration,
  MetaApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListSourcesRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new MetaApi();

  try {
    const data = await api.listSources();
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**SourceList**](SourceList.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

