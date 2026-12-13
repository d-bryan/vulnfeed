# \CpeAPI

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListCpeVendorProducts**](CpeAPI.md#ListCpeVendorProducts) | **Get** /v1/cpes/vendor-products | List CPE vendor/product pairs
[**ListCpes**](CpeAPI.md#ListCpes) | **Get** /v1/cpes/{vendor}/{product} | List the CPEs of a vendor/product pair
[**SearchCpes**](CpeAPI.md#SearchCpes) | **Get** /v1/cpes/search | Search CPEs by title



## ListCpeVendorProducts

> PageCpeVendorProduct ListCpeVendorProducts(ctx).Limit(limit).Cursor(cursor).Execute()

List CPE vendor/product pairs



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func main() {
	limit := int64(789) // int64 | Items per page, 1 to 50. Defaults to 50. (optional) (default to 50)
	cursor := "cursor_example" // string | The nextCursor of the previous page. Omit it for the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CpeAPI.ListCpeVendorProducts(context.Background()).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CpeAPI.ListCpeVendorProducts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCpeVendorProducts`: PageCpeVendorProduct
	fmt.Fprintf(os.Stdout, "Response from `CpeAPI.ListCpeVendorProducts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCpeVendorProductsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int64** | Items per page, 1 to 50. Defaults to 50. | [default to 50]
 **cursor** | **string** | The nextCursor of the previous page. Omit it for the first page. | 

### Return type

[**PageCpeVendorProduct**](PageCpeVendorProduct.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCpes

> PageCpeEntry ListCpes(ctx, vendor, product).Limit(limit).Cursor(cursor).Execute()

List the CPEs of a vendor/product pair



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func main() {
	vendor := "golang" // string | The vendor, exactly as listCpeVendorProducts returns it.
	product := "go" // string | The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards.
	limit := int64(789) // int64 | Items per page, 1 to 50. Defaults to 50. (optional) (default to 50)
	cursor := "cursor_example" // string | The nextCursor of the previous page. Omit it for the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CpeAPI.ListCpes(context.Background(), vendor, product).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CpeAPI.ListCpes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCpes`: PageCpeEntry
	fmt.Fprintf(os.Stdout, "Response from `CpeAPI.ListCpes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vendor** | **string** | The vendor, exactly as listCpeVendorProducts returns it. | 
**product** | **string** | The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListCpesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **limit** | **int64** | Items per page, 1 to 50. Defaults to 50. | [default to 50]
 **cursor** | **string** | The nextCursor of the previous page. Omit it for the first page. | 

### Return type

[**PageCpeEntry**](PageCpeEntry.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchCpes

> CpeSearchResult SearchCpes(ctx).Title(title).Limit(limit).Execute()

Search CPEs by title



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func main() {
	title := "Go Programming Language" // string | The title to match, 1 to 128 characters.
	limit := int64(789) // int64 | At most this many matches, 1 to 50. Defaults to 50. (optional) (default to 50)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CpeAPI.SearchCpes(context.Background()).Title(title).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CpeAPI.SearchCpes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchCpes`: CpeSearchResult
	fmt.Fprintf(os.Stdout, "Response from `CpeAPI.SearchCpes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchCpesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **title** | **string** | The title to match, 1 to 128 characters. | 
 **limit** | **int64** | At most this many matches, 1 to 50. Defaults to 50. | [default to 50]

### Return type

[**CpeSearchResult**](CpeSearchResult.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

