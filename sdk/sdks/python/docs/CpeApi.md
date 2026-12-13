# vulnfeed_sdk.CpeApi

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**list_cpe_vendor_products**](CpeApi.md#list_cpe_vendor_products) | **GET** /v1/cpes/vendor-products | List CPE vendor/product pairs
[**list_cpes**](CpeApi.md#list_cpes) | **GET** /v1/cpes/{vendor}/{product} | List the CPEs of a vendor/product pair
[**search_cpes**](CpeApi.md#search_cpes) | **GET** /v1/cpes/search | Search CPEs by title


# **list_cpe_vendor_products**
> PageCpeVendorProduct list_cpe_vendor_products(limit=limit, cursor=cursor)

List CPE vendor/product pairs

Pages every vendor/product pair with a CPE, current or deprecated, in an enabled CPE feed, by vendor and then product in byte order. Follow nextCursor until it is absent to list them all.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.page_cpe_vendor_product import PageCpeVendorProduct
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
    api_instance = vulnfeed_sdk.CpeApi(api_client)
    limit = 50 # int | Items per page, 1 to 50. Defaults to 50. (optional) (default to 50)
    cursor = 'cursor_example' # str | The nextCursor of the previous page. Omit it for the first page. (optional)

    try:
        # List CPE vendor/product pairs
        api_response = api_instance.list_cpe_vendor_products(limit=limit, cursor=cursor)
        print("The response of CpeApi->list_cpe_vendor_products:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CpeApi->list_cpe_vendor_products: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50]
 **cursor** | **str**| The nextCursor of the previous page. Omit it for the first page. | [optional] 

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
**200** | OK |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **list_cpes**
> PageCpeEntry list_cpes(vendor, product, limit=limit, cursor=cursor)

List the CPEs of a vendor/product pair

Pages the CPEs of enabled CPE feeds whose vendor and product equal the path values exactly, by uri in byte order, current before deprecated. A pair with no such CPE answers an empty page.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.page_cpe_entry import PageCpeEntry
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
    api_instance = vulnfeed_sdk.CpeApi(api_client)
    vendor = 'golang' # str | The vendor, exactly as listCpeVendorProducts returns it.
    product = 'go' # str | The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards.
    limit = 50 # int | Items per page, 1 to 50. Defaults to 50. (optional) (default to 50)
    cursor = 'cursor_example' # str | The nextCursor of the previous page. Omit it for the first page. (optional)

    try:
        # List the CPEs of a vendor/product pair
        api_response = api_instance.list_cpes(vendor, product, limit=limit, cursor=cursor)
        print("The response of CpeApi->list_cpes:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CpeApi->list_cpes: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **vendor** | **str**| The vendor, exactly as listCpeVendorProducts returns it. | 
 **product** | **str**| The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards. | 
 **limit** | **int**| Items per page, 1 to 50. Defaults to 50. | [optional] [default to 50]
 **cursor** | **str**| The nextCursor of the previous page. Omit it for the first page. | [optional] 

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
**200** | OK |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **search_cpes**
> CpeSearchResult search_cpes(title, limit=limit)

Search CPEs by title

Returns the CPEs of the enabled-feed titles most similar to title by Jaro similarity, at most limit, by score descending, then title, then uri. Each title's CPEs come together. Not paged.

### Example


```python
import vulnfeed_sdk
from vulnfeed_sdk.models.cpe_search_result import CpeSearchResult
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
    api_instance = vulnfeed_sdk.CpeApi(api_client)
    title = 'Go Programming Language' # str | The title to match, 1 to 128 characters.
    limit = 50 # int | At most this many matches, 1 to 50. Defaults to 50. (optional) (default to 50)

    try:
        # Search CPEs by title
        api_response = api_instance.search_cpes(title, limit=limit)
        print("The response of CpeApi->search_cpes:\n")
        pprint(api_response)
    except Exception as e:
        print("Exception when calling CpeApi->search_cpes: %s\n" % e)
```



### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **title** | **str**| The title to match, 1 to 128 characters. | 
 **limit** | **int**| At most this many matches, 1 to 50. Defaults to 50. | [optional] [default to 50]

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
**200** | OK |  -  |
**422** | Unprocessable Entity |  -  |
**500** | Internal Server Error |  -  |
**503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

