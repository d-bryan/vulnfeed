# \CveAPI

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetCve**](CveAPI.md#GetCve) | **Get** /v1/cves/{cveId} | Get a CVE
[**GetCvesBatch**](CveAPI.md#GetCvesBatch) | **Post** /v1/cves/batch | Get CVEs in a batch
[**ListCveAdvisories**](CveAPI.md#ListCveAdvisories) | **Get** /v1/cves/advisories/{feed} | List a feed&#39;s advisory-to-CVE mappings
[**ListCveIds**](CveAPI.md#ListCveIds) | **Get** /v1/cves/ids | List CVE IDs
[**ListCvesByCpe**](CveAPI.md#ListCvesByCpe) | **Get** /v1/cves/by-cpe | List CVEs matching a CPE



## GetCve

> CveDetail GetCve(ctx, cveId).Execute()

Get a CVE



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
	cveId := "CVE-2024-3400" // string | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CveAPI.GetCve(context.Background(), cveId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CveAPI.GetCve``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCve`: CveDetail
	fmt.Fprintf(os.Stdout, "Response from `CveAPI.GetCve`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cveId** | **string** | The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**CveDetail**](CveDetail.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCvesBatch

> CveBatch GetCvesBatch(ctx).CveBatchRequest(cveBatchRequest).Execute()

Get CVEs in a batch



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
	cveBatchRequest := *openapiclient.NewCveBatchRequest([]string{"CveIds_example"}) // CveBatchRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CveAPI.GetCvesBatch(context.Background()).CveBatchRequest(cveBatchRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CveAPI.GetCvesBatch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCvesBatch`: CveBatch
	fmt.Fprintf(os.Stdout, "Response from `CveAPI.GetCvesBatch`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetCvesBatchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cveBatchRequest** | [**CveBatchRequest**](CveBatchRequest.md) |  | 

### Return type

[**CveBatch**](CveBatch.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCveAdvisories

> PageAdvisoryCves ListCveAdvisories(ctx, feed).Limit(limit).Cursor(cursor).Execute()

List a feed's advisory-to-CVE mappings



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
	feed := "cisco" // string | The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404.
	limit := int64(789) // int64 | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
	cursor := "cursor_example" // string | The nextCursor of the previous page. Omit it for the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CveAPI.ListCveAdvisories(context.Background(), feed).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CveAPI.ListCveAdvisories``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCveAdvisories`: PageAdvisoryCves
	fmt.Fprintf(os.Stdout, "Response from `CveAPI.ListCveAdvisories`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**feed** | **string** | The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListCveAdvisoriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int64** | Items per page, 1 to 25. Defaults to 25. | [default to 25]
 **cursor** | **string** | The nextCursor of the previous page. Omit it for the first page. | 

### Return type

[**PageAdvisoryCves**](PageAdvisoryCves.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCveIds

> PageString ListCveIds(ctx).Cpe(cpe).Limit(limit).Cursor(cursor).Execute()

List CVE IDs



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
	cpe := "cpe_example" // string | Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. (optional)
	limit := int64(789) // int64 | Items per page, 1 to 50. Defaults to 50. (optional) (default to 50)
	cursor := "cursor_example" // string | The nextCursor of the previous page. Omit it for the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CveAPI.ListCveIds(context.Background()).Cpe(cpe).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CveAPI.ListCveIds``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCveIds`: PageString
	fmt.Fprintf(os.Stdout, "Response from `CveAPI.ListCveIds`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCveIdsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cpe** | **string** | Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | 
 **limit** | **int64** | Items per page, 1 to 50. Defaults to 50. | [default to 50]
 **cursor** | **string** | The nextCursor of the previous page. Omit it for the first page. | 

### Return type

[**PageString**](PageString.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCvesByCpe

> PageCveDetail ListCvesByCpe(ctx).Cpe(cpe).Limit(limit).Cursor(cursor).Execute()

List CVEs matching a CPE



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
	cpe := "cpe_example" // string | A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version.
	limit := int64(789) // int64 | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
	cursor := "cursor_example" // string | The nextCursor of the previous page. Omit it for the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CveAPI.ListCvesByCpe(context.Background()).Cpe(cpe).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CveAPI.ListCvesByCpe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCvesByCpe`: PageCveDetail
	fmt.Fprintf(os.Stdout, "Response from `CveAPI.ListCvesByCpe`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListCvesByCpeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cpe** | **string** | A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version. | 
 **limit** | **int64** | Items per page, 1 to 25. Defaults to 25. | [default to 25]
 **cursor** | **string** | The nextCursor of the previous page. Omit it for the first page. | 

### Return type

[**PageCveDetail**](PageCveDetail.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

