# vulnfeed_sdk.MsrcApi

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_kb_supersedence**](MsrcApi.md#get_kb_supersedence) | **GET** /v1/msrc/kbs/{kbId}/supersedence | Get the updates that supersede a KB
[**get_msrc_vulnerability**](MsrcApi.md#get_msrc_vulnerability) | **GET** /v1/msrc/vulnerabilities/{cveId} | Get a Microsoft vulnerability


# **get_kb_supersedence**
> KbSupersedence get_kb_supersedence(kb_id)

Get the updates that supersede a KB

Returns every KB that supersedes kbId, directly or through others. A KB with no supersedence entry, such as a current update, answers 404.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.kb_supersedence import KbSupersedence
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
    api_instance = vulnfeed_sdk.MsrcApi(api_client)
    kb_id = '4503327' # str | The KB number, 5 to 8 digits, without a KB prefix.

    try:
        # Get the updates that supersede a KB
        api_response = api_instance.get_kb_supersedence(kb_id)
        print("The response of MsrcApi->get_kb_supersedence:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling MsrcApi->get_kb_supersedence: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **kb_id** | **str**| The KB number, 5 to 8 digits, without a KB prefix. | 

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
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **get_msrc_vulnerability**
> MsrcVulnerability get_msrc_vulnerability(cve_id)

Get a Microsoft vulnerability

Returns Microsoft's record of a CVE from the Security Update Guide, through windows-vuln-feed: its products, each with the KBs that fix it, and its revisions. Values are as published; text fields may hold HTML.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.msrc_vulnerability import MsrcVulnerability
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
    api_instance = vulnfeed_sdk.MsrcApi(api_client)
    cve_id = 'CVE-2024-38063' # str | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.

    try:
        # Get a Microsoft vulnerability
        api_response = api_instance.get_msrc_vulnerability(cve_id)
        print("The response of MsrcApi->get_msrc_vulnerability:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling MsrcApi->get_msrc_vulnerability: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cve_id** | **str**| The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | 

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
**200** | OK |  -  |
**404** | Not Found |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

