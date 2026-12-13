# OvalApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**listOvalAdvisories**](OvalApi.md#listOvalAdvisories) | **GET** /v1/oval/{family}/{release}/advisories | List a release&#39;s OVAL advisories with their CVEs |
| [**listOvalAdvisoriesWithHttpInfo**](OvalApi.md#listOvalAdvisoriesWithHttpInfo) | **GET** /v1/oval/{family}/{release}/advisories | List a release&#39;s OVAL advisories with their CVEs |
| [**listOvalByCve**](OvalApi.md#listOvalByCve) | **GET** /v1/oval/{family}/{release}/cves/{cveId} | List the OVAL definitions naming a CVE |
| [**listOvalByCveWithHttpInfo**](OvalApi.md#listOvalByCveWithHttpInfo) | **GET** /v1/oval/{family}/{release}/cves/{cveId} | List the OVAL definitions naming a CVE |
| [**listOvalByPackage**](OvalApi.md#listOvalByPackage) | **GET** /v1/oval/{family}/{release}/packages/{name} | List the OVAL definitions affecting a package |
| [**listOvalByPackageWithHttpInfo**](OvalApi.md#listOvalByPackageWithHttpInfo) | **GET** /v1/oval/{family}/{release}/packages/{name} | List the OVAL definitions affecting a package |



## listOvalAdvisories

> PageOvalAdvisoryCves listOvalAdvisories(family, release, limit, cursor)

List a release&#39;s OVAL advisories with their CVEs

Pages the release&#39;s advisories, such as DSA-6182, USN-8174-1 or RHSA-2022:1728, each with the CVEs it fixes, by advisoryId in byte order. alpine names no advisories and answers an empty page, as does a release not yet loaded. Follow nextCursor until it is absent to list them all.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.OvalApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        OvalApi apiInstance = new OvalApi(defaultClient);
        String family = "debian"; // String | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
        String release = "12"; // String | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            PageOvalAdvisoryCves result = apiInstance.listOvalAdvisories(family, release, limit, cursor);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling OvalApi#listOvalAdvisories");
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
| **family** | **String**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | |
| **release** | **String**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

[**PageOvalAdvisoryCves**](PageOvalAdvisoryCves.md)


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

## listOvalAdvisoriesWithHttpInfo

> ApiResponse<PageOvalAdvisoryCves> listOvalAdvisoriesWithHttpInfo(family, release, limit, cursor)

List a release&#39;s OVAL advisories with their CVEs

Pages the release&#39;s advisories, such as DSA-6182, USN-8174-1 or RHSA-2022:1728, each with the CVEs it fixes, by advisoryId in byte order. alpine names no advisories and answers an empty page, as does a release not yet loaded. Follow nextCursor until it is absent to list them all.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.OvalApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        OvalApi apiInstance = new OvalApi(defaultClient);
        String family = "debian"; // String | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
        String release = "12"; // String | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            ApiResponse<PageOvalAdvisoryCves> response = apiInstance.listOvalAdvisoriesWithHttpInfo(family, release, limit, cursor);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling OvalApi#listOvalAdvisories");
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
| **family** | **String**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | |
| **release** | **String**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

ApiResponse<[**PageOvalAdvisoryCves**](PageOvalAdvisoryCves.md)>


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


## listOvalByCve

> OvalDefinitions listOvalByCve(family, release, cveId, arch)

List the OVAL definitions naming a CVE

Returns every definition of the release whose advisory names the CVE, each once, ordered by definitionId in byte order. Not paged. Before the release has loaded, definitions is empty.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.OvalApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        OvalApi apiInstance = new OvalApi(defaultClient);
        String family = "debian"; // String | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
        String release = "12"; // String | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
        String cveId = "CVE-2024-6387"; // String | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
        String arch = "x86_64"; // String | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it.
        try {
            OvalDefinitions result = apiInstance.listOvalByCve(family, release, cveId, arch);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling OvalApi#listOvalByCve");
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
| **family** | **String**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | |
| **release** | **String**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | |
| **cveId** | **String**| The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | |
| **arch** | **String**| Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [optional] |

### Return type

[**OvalDefinitions**](OvalDefinitions.md)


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

## listOvalByCveWithHttpInfo

> ApiResponse<OvalDefinitions> listOvalByCveWithHttpInfo(family, release, cveId, arch)

List the OVAL definitions naming a CVE

Returns every definition of the release whose advisory names the CVE, each once, ordered by definitionId in byte order. Not paged. Before the release has loaded, definitions is empty.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.OvalApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        OvalApi apiInstance = new OvalApi(defaultClient);
        String family = "debian"; // String | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
        String release = "12"; // String | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
        String cveId = "CVE-2024-6387"; // String | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
        String arch = "x86_64"; // String | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it.
        try {
            ApiResponse<OvalDefinitions> response = apiInstance.listOvalByCveWithHttpInfo(family, release, cveId, arch);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling OvalApi#listOvalByCve");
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
| **family** | **String**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | |
| **release** | **String**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | |
| **cveId** | **String**| The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | |
| **arch** | **String**| Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [optional] |

### Return type

ApiResponse<[**OvalDefinitions**](OvalDefinitions.md)>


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


## listOvalByPackage

> PageOvalDefinition listOvalByPackage(family, release, name, arch, limit, cursor)

List the OVAL definitions affecting a package

Pages the definitions of the release with an affected package named exactly name, each once, by definitionId in byte order. Follow nextCursor until it is absent to list them all. Before the release has loaded, the page is empty. Version comparison is left to the client.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.OvalApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        OvalApi apiInstance = new OvalApi(defaultClient);
        String family = "debian"; // String | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
        String release = "12"; // String | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
        String name = "openssl"; // String | The package name, matched exactly.
        String arch = "x86_64"; // String | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            PageOvalDefinition result = apiInstance.listOvalByPackage(family, release, name, arch, limit, cursor);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling OvalApi#listOvalByPackage");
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
| **family** | **String**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | |
| **release** | **String**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | |
| **name** | **String**| The package name, matched exactly. | |
| **arch** | **String**| Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [optional] |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

[**PageOvalDefinition**](PageOvalDefinition.md)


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

## listOvalByPackageWithHttpInfo

> ApiResponse<PageOvalDefinition> listOvalByPackageWithHttpInfo(family, release, name, arch, limit, cursor)

List the OVAL definitions affecting a package

Pages the definitions of the release with an affected package named exactly name, each once, by definitionId in byte order. Follow nextCursor until it is absent to list them all. Before the release has loaded, the page is empty. Version comparison is left to the client.

### Example

```java
// Import classes:
import io.github.dbryan.vulnfeed.ApiClient;
import io.github.dbryan.vulnfeed.ApiException;
import io.github.dbryan.vulnfeed.ApiResponse;
import io.github.dbryan.vulnfeed.Configuration;
import io.github.dbryan.vulnfeed.models.*;
import io.github.dbryan.vulnfeed.api.OvalApi;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://127.0.0.1:8080");

        OvalApi apiInstance = new OvalApi(defaultClient);
        String family = "debian"; // String | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
        String release = "12"; // String | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
        String name = "openssl"; // String | The package name, matched exactly.
        String arch = "x86_64"; // String | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it.
        Long limit = 25L; // Long | Items per page, 1 to 25. Defaults to 25.
        String cursor = "cursor_example"; // String | The nextCursor of the previous page. Omit it for the first page.
        try {
            ApiResponse<PageOvalDefinition> response = apiInstance.listOvalByPackageWithHttpInfo(family, release, name, arch, limit, cursor);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling OvalApi#listOvalByPackage");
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
| **family** | **String**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | |
| **release** | **String**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | |
| **name** | **String**| The package name, matched exactly. | |
| **arch** | **String**| Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [optional] |
| **limit** | **Long**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25] |
| **cursor** | **String**| The nextCursor of the previous page. Omit it for the first page. | [optional] |

### Return type

ApiResponse<[**PageOvalDefinition**](PageOvalDefinition.md)>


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

