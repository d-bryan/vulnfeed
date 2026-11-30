# vulnfeed_sdk.MetaApi

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**list_sources**](MetaApi.md#list_sources) | **GET** /v1/sources | List sources


# **list_sources**
> SourceList list_sources()

List sources

Returns the status of every configured source, feed and release. States are derived when read; data is refreshed only by running ingest.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.source_list import SourceList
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
    api_instance = vulnfeed_sdk.MetaApi(api_client)

    try:
        # List sources
        api_response = api_instance.list_sources()
        print("The response of MetaApi->list_sources:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling MetaApi->list_sources: %s\n" % e)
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
**200** | OK |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

