# MsrcApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getKbSupersedence**](MsrcApi.md#getKbSupersedence) | **GET** /v1/msrc/kbs/{kbId}/supersedence | Get the updates that supersede a KB |
| [**getKbSupersedenceWithHttpInfo**](MsrcApi.md#getKbSupersedenceWithHttpInfo) | **GET** /v1/msrc/kbs/{kbId}/supersedence | Get the updates that supersede a KB |
| [**getMsrcVulnerability**](MsrcApi.md#getMsrcVulnerability) | **GET** /v1/msrc/vulnerabilities/{cveId} | Get a Microsoft vulnerability |
| [**getMsrcVulnerabilityWithHttpInfo**](MsrcApi.md#getMsrcVulnerabilityWithHttpInfo) | **GET** /v1/msrc/vulnerabilities/{cveId} | Get a Microsoft vulnerability |



## getKbSupersedence

> KbSupersedence getKbSupersedence(kbId)

Get the updates that supersede a KB

Returns every KB that supersedes kbId, directly or through others. A KB with no supersedence entry, such as a current update, answers 404.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.MsrcApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        MsrcApi apiInstance = new MsrcApi(defaultClient);
        String kbId = "4503327"; // String | The KB number, 5 to 8 digits, without a KB prefix.
        try {
            KbSupersedence result = apiInstance.getKbSupersedence(kbId);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling MsrcApi#getKbSupersedence");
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
| **kbId** | **String**| The KB number, 5 to 8 digits, without a KB prefix. | |

### Return type

[**KbSupersedence**](KbSupersedence.md)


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

## getKbSupersedenceWithHttpInfo

> ApiResponse<KbSupersedence> getKbSupersedenceWithHttpInfo(kbId)

Get the updates that supersede a KB

Returns every KB that supersedes kbId, directly or through others. A KB with no supersedence entry, such as a current update, answers 404.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.MsrcApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        MsrcApi apiInstance = new MsrcApi(defaultClient);
        String kbId = "4503327"; // String | The KB number, 5 to 8 digits, without a KB prefix.
        try {
            ApiResponse<KbSupersedence> response = apiInstance.getKbSupersedenceWithHttpInfo(kbId);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling MsrcApi#getKbSupersedence");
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
| **kbId** | **String**| The KB number, 5 to 8 digits, without a KB prefix. | |

### Return type

ApiResponse<[**KbSupersedence**](KbSupersedence.md)>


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


## getMsrcVulnerability

> MsrcVulnerability getMsrcVulnerability(cveId)

Get a Microsoft vulnerability

Returns Microsoft&#39;s record of a CVE from the Security Update Guide, through windows-vuln-feed: its products, each with the KBs that fix it, and its revisions. Values are as published; text fields may hold HTML.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.MsrcApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        MsrcApi apiInstance = new MsrcApi(defaultClient);
        String cveId = "CVE-2024-38063"; // String | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
        try {
            MsrcVulnerability result = apiInstance.getMsrcVulnerability(cveId);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling MsrcApi#getMsrcVulnerability");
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

[**MsrcVulnerability**](MsrcVulnerability.md)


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

## getMsrcVulnerabilityWithHttpInfo

> ApiResponse<MsrcVulnerability> getMsrcVulnerabilityWithHttpInfo(cveId)

Get a Microsoft vulnerability

Returns Microsoft&#39;s record of a CVE from the Security Update Guide, through windows-vuln-feed: its products, each with the KBs that fix it, and its revisions. Values are as published; text fields may hold HTML.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.MsrcApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        MsrcApi apiInstance = new MsrcApi(defaultClient);
        String cveId = "CVE-2024-38063"; // String | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
        try {
            ApiResponse<MsrcVulnerability> response = apiInstance.getMsrcVulnerabilityWithHttpInfo(cveId);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling MsrcApi#getMsrcVulnerability");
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

ApiResponse<[**MsrcVulnerability**](MsrcVulnerability.md)>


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

