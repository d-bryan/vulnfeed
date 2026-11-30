# \OvalAPI

All URIs are relative to *http://127.0.0.1:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListOvalAdvisories**](OvalAPI.md#ListOvalAdvisories) | **Get** /v1/oval/{family}/{release}/advisories | List a release&#39;s OVAL advisories with their CVEs
[**ListOvalByCve**](OvalAPI.md#ListOvalByCve) | **Get** /v1/oval/{family}/{release}/cves/{cveId} | List the OVAL definitions naming a CVE
[**ListOvalByPackage**](OvalAPI.md#ListOvalByPackage) | **Get** /v1/oval/{family}/{release}/packages/{name} | List the OVAL definitions affecting a package



## ListOvalAdvisories

> PageOvalAdvisoryCves ListOvalAdvisories(ctx, family, release).Limit(limit).Cursor(cursor).Execute()

List a release's OVAL advisories with their CVEs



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
	family := "debian" // string | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
	release := "12" // string | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
	limit := int64(789) // int64 | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
	cursor := "cursor_example" // string | The nextCursor of the previous page. Omit it for the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OvalAPI.ListOvalAdvisories(context.Background(), family, release).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OvalAPI.ListOvalAdvisories``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOvalAdvisories`: PageOvalAdvisoryCves
	fmt.Fprintf(os.Stdout, "Response from `OvalAPI.ListOvalAdvisories`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**family** | **string** | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | 
**release** | **string** | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListOvalAdvisoriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **limit** | **int64** | Items per page, 1 to 25. Defaults to 25. | [default to 25]
 **cursor** | **string** | The nextCursor of the previous page. Omit it for the first page. | 

### Return type

[**PageOvalAdvisoryCves**](PageOvalAdvisoryCves.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListOvalByCve

> OvalDefinitions ListOvalByCve(ctx, family, release, cveId).Arch(arch).Execute()

List the OVAL definitions naming a CVE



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
	family := "debian" // string | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
	release := "12" // string | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
	cveId := "CVE-2024-6387" // string | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
	arch := "x86_64" // string | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OvalAPI.ListOvalByCve(context.Background(), family, release, cveId).Arch(arch).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OvalAPI.ListOvalByCve``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOvalByCve`: OvalDefinitions
	fmt.Fprintf(os.Stdout, "Response from `OvalAPI.ListOvalByCve`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**family** | **string** | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | 
**release** | **string** | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | 
**cveId** | **string** | The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListOvalByCveRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **arch** | **string** | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | 

### Return type

[**OvalDefinitions**](OvalDefinitions.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListOvalByPackage

> PageOvalDefinition ListOvalByPackage(ctx, family, release, name).Arch(arch).Limit(limit).Cursor(cursor).Execute()

List the OVAL definitions affecting a package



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
	family := "debian" // string | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
	release := "12" // string | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
	name := "openssl" // string | The package name, matched exactly.
	arch := "x86_64" // string | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. (optional)
	limit := int64(789) // int64 | Items per page, 1 to 25. Defaults to 25. (optional) (default to 25)
	cursor := "cursor_example" // string | The nextCursor of the previous page. Omit it for the first page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OvalAPI.ListOvalByPackage(context.Background(), family, release, name).Arch(arch).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OvalAPI.ListOvalByPackage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListOvalByPackage`: PageOvalDefinition
	fmt.Fprintf(os.Stdout, "Response from `OvalAPI.ListOvalByPackage`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**family** | **string** | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | 
**release** | **string** | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | 
**name** | **string** | The package name, matched exactly. | 

### Other Parameters

Other parameters are passed through a pointer to a apiListOvalByPackageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **arch** | **string** | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | 
 **limit** | **int64** | Items per page, 1 to 25. Defaults to 25. | [default to 25]
 **cursor** | **string** | The nextCursor of the previous page. Omit it for the first page. | 

### Return type

[**PageOvalDefinition**](PageOvalDefinition.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json, application/problem+json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

