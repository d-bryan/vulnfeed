# CpeApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**listCpeVendorProducts**](CpeApi.md#listCpeVendorProducts) | **GET** /v1/cpes/vendor-products | List CPE vendor/product pairs |
| [**listCpeVendorProductsWithHttpInfo**](CpeApi.md#listCpeVendorProductsWithHttpInfo) | **GET** /v1/cpes/vendor-products | List CPE vendor/product pairs |
| [**listCpes**](CpeApi.md#listCpes) | **GET** /v1/cpes/{vendor}/{product} | List the CPEs of a vendor/product pair |
| [**listCpesWithHttpInfo**](CpeApi.md#listCpesWithHttpInfo) | **GET** /v1/cpes/{vendor}/{product} | List the CPEs of a vendor/product pair |
| [**searchCpes**](CpeApi.md#searchCpes) | **GET** /v1/cpes/search | Search CPEs by title |
| [**searchCpesWithHttpInfo**](CpeApi.md#searchCpesWithHttpInfo) | **GET** /v1/cpes/search | Search CPEs by title |



## listCpeVendorProducts

> PageCpeVendorProduct listCpeVendorProducts(limit, cursor)

List CPE vendor/product pairs

Pages every vendor/product pair with a CPE, current or deprecated, in an enabled CPE feed, by vendor and then product in byte order. Follow nextCursor until it is absent to list them all.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CpeApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CpeApi apiInstance = new CpeApi(defaultClient);
        Long limit = 50L; // Long | Items per page, 1 to 50. Defaults to 50.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            PageCpeVendorProduct result = apiInstance.listCpeVendorProducts(limit, cursor);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CpeApi#listCpeVendorProducts");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **limit** | **Long**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

[**PageCpeVendorProduct**](PageCpeVendorProduct.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

## listCpeVendorProductsWithHttpInfo

> ApiResponse<PageCpeVendorProduct> listCpeVendorProductsWithHttpInfo(limit, cursor)

List CPE vendor/product pairs

Pages every vendor/product pair with a CPE, current or deprecated, in an enabled CPE feed, by vendor and then product in byte order. Follow nextCursor until it is absent to list them all.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CpeApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CpeApi apiInstance = new CpeApi(defaultClient);
        Long limit = 50L; // Long | Items per page, 1 to 50. Defaults to 50.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            ApiResponse<PageCpeVendorProduct> response = apiInstance.listCpeVendorProductsWithHttpInfo(limit, cursor);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CpeApi#listCpeVendorProducts");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **limit** | **Long**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

ApiResponse<[**PageCpeVendorProduct**](PageCpeVendorProduct.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |


## listCpes

> PageCpeEntry listCpes(vendor, product, limit, cursor)

List the CPEs of a vendor/product pair

Pages the CPEs of enabled CPE feeds whose vendor and product equal the path values exactly, by uri in byte order, current before deprecated. A pair with no such CPE answers an empty page.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CpeApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CpeApi apiInstance = new CpeApi(defaultClient);
        String vendor = "golang"; // String | The vendor, exactly as listCpeVendorProducts returns it.
        String product = "go"; // String | The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards.
        Long limit = 50L; // Long | Items per page, 1 to 50. Defaults to 50.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            PageCpeEntry result = apiInstance.listCpes(vendor, product, limit, cursor);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CpeApi#listCpes");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vendor** | **String**| The vendor, exactly as listCpeVendorProducts returns it. | |
| **product** | **String**| The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards. | |
| **limit** | **Long**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

[**PageCpeEntry**](PageCpeEntry.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

## listCpesWithHttpInfo

> ApiResponse<PageCpeEntry> listCpesWithHttpInfo(vendor, product, limit, cursor)

List the CPEs of a vendor/product pair

Pages the CPEs of enabled CPE feeds whose vendor and product equal the path values exactly, by uri in byte order, current before deprecated. A pair with no such CPE answers an empty page.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CpeApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CpeApi apiInstance = new CpeApi(defaultClient);
        String vendor = "golang"; // String | The vendor, exactly as listCpeVendorProducts returns it.
        String product = "go"; // String | The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards.
        Long limit = 50L; // Long | Items per page, 1 to 50. Defaults to 50.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            ApiResponse<PageCpeEntry> response = apiInstance.listCpesWithHttpInfo(vendor, product, limit, cursor);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CpeApi#listCpes");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **vendor** | **String**| The vendor, exactly as listCpeVendorProducts returns it. | |
| **product** | **String**| The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards. | |
| **limit** | **Long**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

ApiResponse<[**PageCpeEntry**](PageCpeEntry.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |


## searchCpes

> CpeSearchResult searchCpes(title, limit)

Search CPEs by title

Returns the CPEs of the enabled-feed titles most similar to title by Jaro similarity, at most limit, by score descending, then title, then uri. Each title&#39;s CPEs come together. Not paged.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CpeApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CpeApi apiInstance = new CpeApi(defaultClient);
        String title = "Go Programming Language"; // String | The title to match, 1 to 128 characters.
        Long limit = 50L; // Long | At most this many matches, 1 to 50. Defaults to 50.
        try {
            CpeSearchResult result = apiInstance.searchCpes(title, limit);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CpeApi#searchCpes");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **title** | **String**| The title to match, 1 to 128 characters. | |
| **limit** | **Long**| At most this many matches, 1 to 50. Defaults to 50. | [optional] [default to 50] |

### Return type

[**CpeSearchResult**](CpeSearchResult.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

## searchCpesWithHttpInfo

> ApiResponse<CpeSearchResult> searchCpesWithHttpInfo(title, limit)

Search CPEs by title

Returns the CPEs of the enabled-feed titles most similar to title by Jaro similarity, at most limit, by score descending, then title, then uri. Each title&#39;s CPEs come together. Not paged.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CpeApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CpeApi apiInstance = new CpeApi(defaultClient);
        String title = "Go Programming Language"; // String | The title to match, 1 to 128 characters.
        Long limit = 50L; // Long | At most this many matches, 1 to 50. Defaults to 50.
        try {
            ApiResponse<CpeSearchResult> response = apiInstance.searchCpesWithHttpInfo(title, limit);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CpeApi#searchCpes");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **title** | **String**| The title to match, 1 to 128 characters. | |
| **limit** | **Long**| At most this many matches, 1 to 50. Defaults to 50. | [optional] [default to 50] |

### Return type

ApiResponse<[**CpeSearchResult**](CpeSearchResult.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

