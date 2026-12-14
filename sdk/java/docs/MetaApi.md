# MetaApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**listSources**](MetaApi.md#listSources) | **GET** /v1/sources | List sources |
| [**listSourcesWithHttpInfo**](MetaApi.md#listSourcesWithHttpInfo) | **GET** /v1/sources | List sources |



## listSources

> SourceList listSources()

List sources

Returns the status of every configured source, feed and release. States are derived when read; data is refreshed only by running ingest.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.MetaApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        MetaApi apiInstance = new MetaApi(defaultClient);
        try {
            SourceList result = apiInstance.listSources();
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling MetaApi#listSources");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**SourceList**](SourceList.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

## listSourcesWithHttpInfo

> ApiResponse<SourceList> listSourcesWithHttpInfo()

List sources

Returns the status of every configured source, feed and release. States are derived when read; data is refreshed only by running ingest.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.MetaApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        MetaApi apiInstance = new MetaApi(defaultClient);
        try {
            ApiResponse<SourceList> response = apiInstance.listSourcesWithHttpInfo();
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling MetaApi#listSources");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

This endpoint does not need any parameter.

### Return type

ApiResponse<[**SourceList**](SourceList.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

