# OvalApi

All URIs are relative to *http://127.0.0.1:8080*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**listOvalAdvisories**](OvalApi.md#listovaladvisories) | **GET** /v1/oval/{family}/{release}/advisories | List a release\&#39;s OVAL advisories with their CVEs |
| [**listOvalByCve**](OvalApi.md#listovalbycve) | **GET** /v1/oval/{family}/{release}/cves/{cveId} | List the OVAL definitions naming a CVE |
| [**listOvalByPackage**](OvalApi.md#listovalbypackage) | **GET** /v1/oval/{family}/{release}/packages/{name} | List the OVAL definitions affecting a package |



## listOvalAdvisories

> PageOvalAdvisoryCves listOvalAdvisories(family, release, limit, cursor)

List a release\&#39;s OVAL advisories with their CVEs

Pages the release\&#39;s advisories, such as DSA-6182, USN-8174-1 or RHSA-2022:1728, each with the CVEs it fixes, by advisoryId in byte order. alpine names no advisories and answers an empty page, as does a release not yet loaded. Follow nextCursor until it is absent to list them all.

### Example

```ts
import {
  Configuration,
  OvalApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListOvalAdvisoriesRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new OvalApi();

  const body = {
    // string | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
    family: debian,
    // string | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
    release: 12,
    // number | Items per page, 1 to 25. Defaults to 25. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListOvalAdvisoriesRequest;

  try {
    const data = await api.listOvalAdvisories(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **family** | `string` | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | [Defaults to `undefined`] |
| **release** | `string` | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | [Defaults to `undefined`] |
| **limit** | `number` | Items per page, 1 to 25. Defaults to 25. | [Optional] [Defaults to `25`] |
| **cursor** | `string` | The nextCursor of the previous page. Omit it for the first page. | [Optional] [Defaults to `undefined`] |

### Return type

[**PageOvalAdvisoryCves**](PageOvalAdvisoryCves.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listOvalByCve

> OvalDefinitions listOvalByCve(family, release, cveId, arch)

List the OVAL definitions naming a CVE

Returns every definition of the release whose advisory names the CVE, each once, ordered by definitionId in byte order. Not paged. Before the release has loaded, definitions is empty.

### Example

```ts
import {
  Configuration,
  OvalApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListOvalByCveRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new OvalApi();

  const body = {
    // string | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
    family: debian,
    // string | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
    release: 12,
    // string | The CVE ID, in upper case: CVE-<year>-<4 or more digits>.
    cveId: CVE-2024-6387,
    // string | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. (optional)
    arch: x86_64,
  } satisfies ListOvalByCveRequest;

  try {
    const data = await api.listOvalByCve(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **family** | `string` | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | [Defaults to `undefined`] |
| **release** | `string` | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | [Defaults to `undefined`] |
| **cveId** | `string` | The CVE ID, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. | [Defaults to `undefined`] |
| **arch** | `string` | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [Optional] [Defaults to `undefined`] |

### Return type

[**OvalDefinitions**](OvalDefinitions.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listOvalByPackage

> PageOvalDefinition listOvalByPackage(family, release, name, arch, limit, cursor)

List the OVAL definitions affecting a package

Pages the definitions of the release with an affected package named exactly name, each once, by definitionId in byte order. Follow nextCursor until it is absent to list them all. Before the release has loaded, the page is empty. Version comparison is left to the client.

### Example

```ts
import {
  Configuration,
  OvalApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListOvalByPackageRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new OvalApi();

  const body = {
    // string | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404.
    family: debian,
    // string | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404.
    release: 12,
    // string | The package name, matched exactly.
    name: openssl,
    // string | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. (optional)
    arch: x86_64,
    // number | Items per page, 1 to 25. Defaults to 25. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListOvalByPackageRequest;

  try {
    const data = await api.listOvalByPackage(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **family** | `string` | The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404. | [Defaults to `undefined`] |
| **release** | `string` | A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404. | [Defaults to `undefined`] |
| **name** | `string` | The package name, matched exactly. | [Defaults to `undefined`] |
| **arch** | `string` | Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it. | [Optional] [Defaults to `undefined`] |
| **limit** | `number` | Items per page, 1 to 25. Defaults to 25. | [Optional] [Defaults to `25`] |
| **cursor** | `string` | The nextCursor of the previous page. Omit it for the first page. | [Optional] [Defaults to `undefined`] |

### Return type

[**PageOvalDefinition**](PageOvalDefinition.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **404** | Not Found |  -  |
| **422** | Unprocessable Entity |  -  |
| **500** | Internal Server Error |  -  |
| **503** | Service Unavailable |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

