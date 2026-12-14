# vulnfeed_sdk.OvalApi

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**list_oval_advisories**](OvalApi.md#list_oval_advisories) | **GET** /v1/oval/{family}/{release}/advisories | List a release&#39;s OVAL advisories with their CVEs
[**list_oval_by_cve**](OvalApi.md#list_oval_by_cve) | **GET** /v1/oval/{family}/{release}/cves/{cveId} | List the OVAL definitions naming a CVE
[**list_oval_by_package**](OvalApi.md#list_oval_by_package) | **GET** /v1/oval/{family}/{release}/packages/{name} | List the OVAL definitions affecting a package


# **list_oval_advisories**
> PageOvalAdvisoryCves list_oval_advisories(family, release, limit=limit, cursor=cursor)

List a release's OVAL advisories with their CVEs

Pages the release's advisories, such as DSA-6182, USN-8174-1 or RHSA-2022:1728, each with the CVEs it fixes, by advisoryId in byte order. alpine names no advisories and answers an empty page, as does a release not yet loaded. Follow nextCursor until it is absent to list them all.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.page_oval_advisory_cves import PageOvalAdvisoryCves
from vulnfeed_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to http://127.0.0.1:8080
# See configuration.py for a list of all supported configuration parameters.
configuration = vulnfeed_sdk.Configuration(
    host = "http://127.0.0.1:8080"
)


# Enter a context with an instance of the API client
with vulnfeed_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = vulnfeed_sdk.OvalApi(api_client)
    family = 'debian' # str | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
    release = '12' # str | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
    limit = 25 # int | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
    cursor = 'cursor_example' # str | The nextCursor of the previous page. Omit it for the first page. (optional)

    try:
        # List a release's OVAL advisories with their CVEs
        api_response = api_instance.list_oval_advisories(family, release, limit=limit, cursor=cursor)
        print("The response of OvalApi->list_oval_advisories:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling OvalApi->list_oval_advisories: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **family** | **str**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | 
 **release** | **str**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | 
 **limit** | **int**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25]
 **cursor** | **str**| The nextCursor of the previous page. Omit it for the first page. | [optional] 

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
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **list_oval_by_cve**
> OvalDefinitions list_oval_by_cve(family, release, cve_id, arch=arch)

List the OVAL definitions naming a CVE

Returns every definition of the release whose advisory names the CVE, each once, ordered by definitionId in byte order. Not paged. Before the release has loaded, definitions is empty.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.oval_definitions import OvalDefinitions
from vulnfeed_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to http://127.0.0.1:8080
# See configuration.py for a list of all supported configuration parameters.
configuration = vulnfeed_sdk.Configuration(
    host = "http://127.0.0.1:8080"
)


# Enter a context with an instance of the API client
with vulnfeed_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = vulnfeed_sdk.OvalApi(api_client)
    family = 'debian' # str | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
    release = '12' # str | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
    cve_id = 'CVE-2024-6387' # str | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
    arch = 'x86_64' # str | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. (optional)

    try:
        # List the OVAL definitions naming a CVE
        api_response = api_instance.list_oval_by_cve(family, release, cve_id, arch=arch)
        print("The response of OvalApi->list_oval_by_cve:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling OvalApi->list_oval_by_cve: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **family** | **str**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | 
 **release** | **str**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | 
 **cve_id** | **str**| The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | 
 **arch** | **str**| Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [optional] 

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
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **list_oval_by_package**
> PageOvalDefinition list_oval_by_package(family, release, name, arch=arch, limit=limit, cursor=cursor)

List the OVAL definitions affecting a package

Pages the definitions of the release with an affected package named exactly name, each once, by definitionId in byte order. Follow nextCursor until it is absent to list them all. Before the release has loaded, the page is empty. Version comparison is left to the client.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.page_oval_definition import PageOvalDefinition
from vulnfeed_sdk.rest import ApiException
from pprint import pprint

# Defining the host is optional and defaults to http://127.0.0.1:8080
# See configuration.py for a list of all supported configuration parameters.
configuration = vulnfeed_sdk.Configuration(
    host = "http://127.0.0.1:8080"
)


# Enter a context with an instance of the API client
with vulnfeed_sdk.ApiClient(configuration) as api_client:
    # Create an instance of the API class
    api_instance = vulnfeed_sdk.OvalApi(api_client)
    family = 'debian' # str | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
    release = '12' # str | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
    name = 'openssl' # str | The package name, matched exactly.
    arch = 'x86_64' # str | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. (optional)
    limit = 25 # int | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
    cursor = 'cursor_example' # str | The nextCursor of the previous page. Omit it for the first page. (optional)

    try:
        # List the OVAL definitions affecting a package
        api_response = api_instance.list_oval_by_package(family, release, name, arch=arch, limit=limit, cursor=cursor)
        print("The response of OvalApi->list_oval_by_package:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling OvalApi->list_oval_by_package: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **family** | **str**| The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | 
 **release** | **str**| A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | 
 **name** | **str**| The package name, matched exactly. | 
 **arch** | **str**| Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [optional] 
 **limit** | **int**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25]
 **cursor** | **str**| The nextCursor of the previous page. Omit it for the first page. | [optional] 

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
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

