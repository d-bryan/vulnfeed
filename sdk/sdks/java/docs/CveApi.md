# CveApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getCve**](CveApi.md#getCve) | **GET** /v1/cves/{cveId} | Get a CVE |
| [**getCveWithHttpInfo**](CveApi.md#getCveWithHttpInfo) | **GET** /v1/cves/{cveId} | Get a CVE |
| [**getCvesBatch**](CveApi.md#getCvesBatch) | **POST** /v1/cves/batch | Get CVEs in a batch |
| [**getCvesBatchWithHttpInfo**](CveApi.md#getCvesBatchWithHttpInfo) | **POST** /v1/cves/batch | Get CVEs in a batch |
| [**listCveAdvisories**](CveApi.md#listCveAdvisories) | **GET** /v1/cves/advisories/{feed} | List a feed&#39;s advisory-to-CVE mappings |
| [**listCveAdvisoriesWithHttpInfo**](CveApi.md#listCveAdvisoriesWithHttpInfo) | **GET** /v1/cves/advisories/{feed} | List a feed&#39;s advisory-to-CVE mappings |
| [**listCveIds**](CveApi.md#listCveIds) | **GET** /v1/cves/ids | List CVE IDs |
| [**listCveIdsWithHttpInfo**](CveApi.md#listCveIdsWithHttpInfo) | **GET** /v1/cves/ids | List CVE IDs |
| [**listCvesByCpe**](CveApi.md#listCvesByCpe) | **GET** /v1/cves/by-cpe | List CVEs matching a CPE |
| [**listCvesByCpeWithHttpInfo**](CveApi.md#listCvesByCpeWithHttpInfo) | **GET** /v1/cves/by-cpe | List CVEs matching a CPE |



## getCve

> CveDetail getCve(cveId)

Get a CVE

Returns what each CVE feed says about the CVE, one array per feed, as each feed states it. A feed with no record for the CVE, or disabled in configuration, has an empty array.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String cveId = "CVE-2024-3400"; // String | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
        try {
            CveDetail result = apiInstance.getCve(cveId);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#getCve");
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
| **cveId** | **String**| The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | |

### Return type

[**CveDetail**](CveDetail.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

## getCveWithHttpInfo

> ApiResponse<CveDetail> getCveWithHttpInfo(cveId)

Get a CVE

Returns what each CVE feed says about the CVE, one array per feed, as each feed states it. A feed with no record for the CVE, or disabled in configuration, has an empty array.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String cveId = "CVE-2024-3400"; // String | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
        try {
            ApiResponse<CveDetail> response = apiInstance.getCveWithHttpInfo(cveId);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#getCve");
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
| **cveId** | **String**| The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | |

### Return type

ApiResponse<[**CveDetail**](CveDetail.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |


## getCvesBatch

> CveBatch getCvesBatch(cveBatchRequest)

Get CVEs in a batch

Returns the known CVEs among 1 to 50 IDs, in the order the IDs were first given. Unknown IDs are left out; a repeated ID is answered once.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        CveBatchRequest cveBatchRequest = new CveBatchRequest(); // CveBatchRequest | 
        try {
            CveBatch result = apiInstance.getCvesBatch(cveBatchRequest);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#getCvesBatch");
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
| **cveBatchRequest** | [**CveBatchRequest**](CveBatchRequest.md)|  | |

### Return type

[**CveBatch**](CveBatch.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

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

## getCvesBatchWithHttpInfo

> ApiResponse<CveBatch> getCvesBatchWithHttpInfo(cveBatchRequest)

Get CVEs in a batch

Returns the known CVEs among 1 to 50 IDs, in the order the IDs were first given. Unknown IDs are left out; a repeated ID is answered once.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        CveBatchRequest cveBatchRequest = new CveBatchRequest(); // CveBatchRequest | 
        try {
            ApiResponse<CveBatch> response = apiInstance.getCvesBatchWithHttpInfo(cveBatchRequest);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#getCvesBatch");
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
| **cveBatchRequest** | [**CveBatchRequest**](CveBatchRequest.md)|  | |

### Return type

ApiResponse<[**CveBatch**](CveBatch.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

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


## listCveAdvisories

> PageAdvisoryCves listCveAdvisories(feed, limit, cursor)

List a feed&#39;s advisory-to-CVE mappings

Pages the advisories of one advisory feed, ordered by advisory ID, each with the CVEs it covers. An advisory that names no CVE is left out. A feed disabled in configuration answers an empty page.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String feed = "cisco"; // String | The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            PageAdvisoryCves result = apiInstance.listCveAdvisories(feed, limit, cursor);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#listCveAdvisories");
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
| **feed** | **String**| The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404. | |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

[**PageAdvisoryCves**](PageAdvisoryCves.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

## listCveAdvisoriesWithHttpInfo

> ApiResponse<PageAdvisoryCves> listCveAdvisoriesWithHttpInfo(feed, limit, cursor)

List a feed&#39;s advisory-to-CVE mappings

Pages the advisories of one advisory feed, ordered by advisory ID, each with the CVEs it covers. An advisory that names no CVE is left out. A feed disabled in configuration answers an empty page.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String feed = "cisco"; // String | The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            ApiResponse<PageAdvisoryCves> response = apiInstance.listCveAdvisoriesWithHttpInfo(feed, limit, cursor);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#listCveAdvisories");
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
| **feed** | **String**| The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404. | |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

ApiResponse<[**PageAdvisoryCves**](PageAdvisoryCves.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |


## listCveIds

> PageString listCveIds(cpe, limit, cursor)

List CVE IDs

Pages the IDs of every CVE that an enabled CVE feed has, or with cpe only those matching that CPE, in numeric order: by year, then by number. Only IDs of the form CVE-YYYY-NNNN... are listed. Follow nextCursor until it is absent to list them all.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String cpe = "cpe_example"; // String | Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version.
        Long limit = 50L; // Long | Items per page, 1 to 50. Defaults to 50.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            PageString result = apiInstance.listCveIds(cpe, limit, cursor);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#listCveIds");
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
| **cpe** | **String**| Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | [optional] |
| **limit** | **Long**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

[**PageString**](PageString.md)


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

## listCveIdsWithHttpInfo

> ApiResponse<PageString> listCveIdsWithHttpInfo(cpe, limit, cursor)

List CVE IDs

Pages the IDs of every CVE that an enabled CVE feed has, or with cpe only those matching that CPE, in numeric order: by year, then by number. Only IDs of the form CVE-YYYY-NNNN... are listed. Follow nextCursor until it is absent to list them all.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String cpe = "cpe_example"; // String | Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version.
        Long limit = 50L; // Long | Items per page, 1 to 50. Defaults to 50.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            ApiResponse<PageString> response = apiInstance.listCveIdsWithHttpInfo(cpe, limit, cursor);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#listCveIds");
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
| **cpe** | **String**| Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | [optional] |
| **limit** | **Long**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

ApiResponse<[**PageString**](PageString.md)>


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


## listCvesByCpe

> PageCveDetail listCvesByCpe(cpe, limit, cursor)

List CVEs matching a CPE

Pages the details of the CVEs matching a CPE, in the same order as listCveIds with that cpe. Each detail keeps only the records that match the CPE.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String cpe = "cpe_example"; // String | A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            PageCveDetail result = apiInstance.listCvesByCpe(cpe, limit, cursor);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#listCvesByCpe");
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
| **cpe** | **String**| A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

[**PageCveDetail**](PageCveDetail.md)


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

## listCvesByCpeWithHttpInfo

> ApiResponse<PageCveDetail> listCvesByCpeWithHttpInfo(cpe, limit, cursor)

List CVEs matching a CPE

Pages the details of the CVEs matching a CPE, in the same order as listCveIds with that cpe. Each detail keeps only the records that match the CPE.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.CveApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        CveApi apiInstance = new CveApi(defaultClient);
        String cpe = "cpe_example"; // String | A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            ApiResponse<PageCveDetail> response = apiInstance.listCvesByCpeWithHttpInfo(cpe, limit, cursor);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling CveApi#listCvesByCpe");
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
| **cpe** | **String**| A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

ApiResponse<[**PageCveDetail**](PageCveDetail.md)>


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

