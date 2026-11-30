# MetaApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**health**](MetaApi.md#health) | **GET** /healthz | Liveness |
| [**listSources**](MetaApi.md#listsources) | **GET** /v1/sources | List sources |
| [**ready**](MetaApi.md#ready) | **GET** /readyz | Readiness |



## health

> HealthStatus health()

Liveness

Returns 200 while the serve process runs.

### Example

```ts
import {
  Configuration,
  MetaApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { HealthRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new MetaApi();

  try {
    const data = await api.health();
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

[**HealthStatus**](HealthStatus.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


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


## ready

> ReadyStatus ready()

Readiness

Returns 200 when the database answers on serve\&#39;s read-only connection, 503 otherwise.

### Example

```ts
import {
  Configuration,
  MetaApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ReadyRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new MetaApi();

  try {
    const data = await api.ready();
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

[**ReadyStatus**](ReadyStatus.md)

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

