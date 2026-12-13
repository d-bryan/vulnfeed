# \MsrcAPI

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetKbSupersedence**](MsrcAPI.md#GetKbSupersedence) | **Get** /v1/msrc/kbs/{kbId}/supersedence | Get the updates that supersede a KB
[**GetMsrcVulnerability**](MsrcAPI.md#GetMsrcVulnerability) | **Get** /v1/msrc/vulnerabilities/{cveId} | Get a Microsoft vulnerability



## GetKbSupersedence

> KbSupersedence GetKbSupersedence(ctx, kbId).Execute()

Get the updates that supersede a KB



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
	kbId := "4503327" // string | The KB number, 5 to 8 digits, without a KB prefix.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MsrcAPI.GetKbSupersedence(context.Background(), kbId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MsrcAPI.GetKbSupersedence``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetKbSupersedence`: KbSupersedence
	fmt.Fprintf(os.Stdout, "Response from `MsrcAPI.GetKbSupersedence`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**kbId** | **string** | The KB number, 5 to 8 digits, without a KB prefix. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetKbSupersedenceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**KbSupersedence**](KbSupersedence.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMsrcVulnerability

> MsrcVulnerability GetMsrcVulnerability(ctx, cveId).Execute()

Get a Microsoft vulnerability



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
	cveId := "CVE-2024-38063" // string | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MsrcAPI.GetMsrcVulnerability(context.Background(), cveId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MsrcAPI.GetMsrcVulnerability``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMsrcVulnerability`: MsrcVulnerability
	fmt.Fprintf(os.Stdout, "Response from `MsrcAPI.GetMsrcVulnerability`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**cveId** | **string** | The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMsrcVulnerabilityRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MsrcVulnerability**](MsrcVulnerability.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

