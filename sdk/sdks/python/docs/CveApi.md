# vulnfeed_sdk.CveApi

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_cve**](CveApi.md#get_cve) | **GET** /v1/cves/{cveId} | Get a CVE
[**get_cves_batch**](CveApi.md#get_cves_batch) | **POST** /v1/cves/batch | Get CVEs in a batch
[**list_cve_advisories**](CveApi.md#list_cve_advisories) | **GET** /v1/cves/advisories/{feed} | List a feed&#39;s advisory-to-CVE mappings
[**list_cve_ids**](CveApi.md#list_cve_ids) | **GET** /v1/cves/ids | List CVE IDs
[**list_cves_by_cpe**](CveApi.md#list_cves_by_cpe) | **GET** /v1/cves/by-cpe | List CVEs matching a CPE


# **get_cve**
> CveDetail get_cve(cve_id)

Get a CVE

Returns what each CVE feed says about the CVE, one array per feed, as each feed states it. A feed with no record for the CVE, or disabled in configuration, has an empty array.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.cve_detail import CveDetail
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
    api_instance = vulnfeed_sdk.CveApi(api_client)
    cve_id = 'CVE-2024-3400' # str | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.

    try:
        # Get a CVE
        api_response = api_instance.get_cve(cve_id)
        print("The response of CveApi->get_cve:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CveApi->get_cve: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cve_id** | **str**| The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | 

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
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_cves_batch**
> CveBatch get_cves_batch(cve_batch_request)

Get CVEs in a batch

Returns the known CVEs among 1 to 50 IDs, in the order the IDs were first given. Unknown IDs are left out; a repeated ID is answered once.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.cve_batch import CveBatch
from vulnfeed_sdk.models.cve_batch_request import CveBatchRequest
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
    api_instance = vulnfeed_sdk.CveApi(api_client)
    cve_batch_request = vulnfeed_sdk.CveBatchRequest() # CveBatchRequest | 

    try:
        # Get CVEs in a batch
        api_response = api_instance.get_cves_batch(cve_batch_request)
        print("The response of CveApi->get_cves_batch:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CveApi->get_cves_batch: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cve_batch_request** | [**CveBatchRequest**](CveBatchRequest.md)|  | 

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
**200** | OK |  -  |
**400** | Bad Request |  -  |
**408** | Request Timeout |  -  |
**413** | Request Entity Too Large |  -  |
**415** | Unsupported Media Type |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **list_cve_advisories**
> PageAdvisoryCves list_cve_advisories(feed, limit=limit, cursor=cursor)

List a feed's advisory-to-CVE mappings

Pages the advisories of one advisory feed, ordered by advisory ID, each with the CVEs it covers. An advisory that names no CVE is left out. A feed disabled in configuration answers an empty page.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.page_advisory_cves import PageAdvisoryCves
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
    api_instance = vulnfeed_sdk.CveApi(api_client)
    feed = 'cisco' # str | The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404.
    limit = 25 # int | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
    cursor = 'cursor_example' # str | The nextCursor of the previous page. Omit it for the first page. (optional)

    try:
        # List a feed's advisory-to-CVE mappings
        api_response = api_instance.list_cve_advisories(feed, limit=limit, cursor=cursor)
        print("The response of CveApi->list_cve_advisories:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CveApi->list_cve_advisories: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **feed** | **str**| The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404. | 
 **limit** | **int**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25]
 **cursor** | **str**| The nextCursor of the previous page. Omit it for the first page. | [optional] 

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
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **list_cve_ids**
> PageString list_cve_ids(cpe=cpe, limit=limit, cursor=cursor)

List CVE IDs

Pages the IDs of every CVE that an enabled CVE feed has, or with cpe only those matching that CPE, in numeric order: by year, then by number. Only IDs of the form CVE-YYYY-NNNN... are listed. Follow nextCursor until it is absent to list them all.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.page_string import PageString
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
    api_instance = vulnfeed_sdk.CveApi(api_client)
    cpe = 'cpe_example' # str | Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. (optional)
    limit = 50 # int | Items per page, 1 to 50. Defaults to 50. (optional) (default to 50)
    cursor = 'cursor_example' # str | The nextCursor of the previous page. Omit it for the first page. (optional)

    try:
        # List CVE IDs
        api_response = api_instance.list_cve_ids(cpe=cpe, limit=limit, cursor=cursor)
        print("The response of CveApi->list_cve_ids:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CveApi->list_cve_ids: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cpe** | **str**| Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | [optional] 
 **limit** | **int**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50]
 **cursor** | **str**| The nextCursor of the previous page. Omit it for the first page. | [optional] 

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
**200** | OK |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **list_cves_by_cpe**
> PageCveDetail list_cves_by_cpe(cpe, limit=limit, cursor=cursor)

List CVEs matching a CPE

Pages the details of the CVEs matching a CPE, in the same order as listCveIds with that cpe. Each detail keeps only the records that match the CPE.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.page_cve_detail import PageCveDetail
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
    api_instance = vulnfeed_sdk.CveApi(api_client)
    cpe = 'cpe_example' # str | A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version.
    limit = 25 # int | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
    cursor = 'cursor_example' # str | The nextCursor of the previous page. Omit it for the first page. (optional)

    try:
        # List CVEs matching a CPE
        api_response = api_instance.list_cves_by_cpe(cpe, limit=limit, cursor=cursor)
        print("The response of CveApi->list_cves_by_cpe:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CveApi->list_cves_by_cpe: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cpe** | **str**| A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | 
 **limit** | **int**| Items per page, 1 to 25. Defaults to 25. | [optional] [default to 25]
 **cursor** | **str**| The nextCursor of the previous page. Omit it for the first page. | [optional] 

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
**200** | OK |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

