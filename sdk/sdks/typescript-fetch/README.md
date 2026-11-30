# @d-bryan/vulnfeed-sdk-fetch@0.1.0

A TypeScript SDK client for the 127.0.0.1 API.

## Usage

First, install the SDK from npm.

```bash
npm install @d-bryan/vulnfeed-sdk-fetch --save
```

Next, try it out.


```ts
import {
  Configuration,
  CpeApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { ListCpeVendorProductsRequest } from '@d-bryan/vulnfeed-sdk-fetch';

async function example() {
  console.log("🚀 Testing @d-bryan/vulnfeed-sdk-fetch SDK...");
  const api = new CpeApi();

  const body = {
    // number | Items per page, 1 to 50. Defaults to 50. (optional)
    limit: 789,
    // string | The nextCursor of the previous page. Omit it for the first page. (optional)
    cursor: cursor_example,
  } satisfies ListCpeVendorProductsRequest;

  try {
    const data = await api.listCpeVendorProducts(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```


## Documentation

### API Endpoints

All URIs are relative to *http://127.0.0.1:8080*

| Class | Method | HTTP request | Description
| ----- | ------ | ------------ | -------------
*CpeApi* | [**listCpeVendorProducts**](docs/CpeApi.md#listcpevendorproducts) | **GET** /v1/cpes/vendor-products | List CPE vendor/product pairs
*CpeApi* | [**listCpes**](docs/CpeApi.md#listcpes) | **GET** /v1/cpes/{vendor}/{product} | List the CPEs of a vendor/product pair
*CpeApi* | [**searchCpes**](docs/CpeApi.md#searchcpes) | **GET** /v1/cpes/search | Search CPEs by title
*CveApi* | [**getCve**](docs/CveApi.md#getcve) | **GET** /v1/cves/{cveId} | Get a CVE
*CveApi* | [**getCvesBatch**](docs/CveApi.md#getcvesbatch) | **POST** /v1/cves/batch | Get CVEs in a batch
*CveApi* | [**listCveAdvisories**](docs/CveApi.md#listcveadvisories) | **GET** /v1/cves/advisories/{feed} | List a feed\&#39;s advisory-to-CVE mappings
*CveApi* | [**listCveIds**](docs/CveApi.md#listcveids) | **GET** /v1/cves/ids | List CVE IDs
*CveApi* | [**listCvesByCpe**](docs/CveApi.md#listcvesbycpe) | **GET** /v1/cves/by-cpe | List CVEs matching a CPE
*MetaApi* | [**health**](docs/MetaApi.md#health) | **GET** /healthz | Liveness
*MetaApi* | [**listSources**](docs/MetaApi.md#listsources) | **GET** /v1/sources | List sources
*MetaApi* | [**ready**](docs/MetaApi.md#ready) | **GET** /readyz | Readiness
*MsrcApi* | [**getKbSupersedence**](docs/MsrcApi.md#getkbsupersedence) | **GET** /v1/msrc/kbs/{kbId}/supersedence | Get the updates that supersede a KB
*MsrcApi* | [**getMsrcVulnerability**](docs/MsrcApi.md#getmsrcvulnerability) | **GET** /v1/msrc/vulnerabilities/{cveId} | Get a Microsoft vulnerability
*OvalApi* | [**listOvalAdvisories**](docs/OvalApi.md#listovaladvisories) | **GET** /v1/oval/{family}/{release}/advisories | List a release\&#39;s OVAL advisories with their CVEs
*OvalApi* | [**listOvalByCve**](docs/OvalApi.md#listovalbycve) | **GET** /v1/oval/{family}/{release}/cves/{cveId} | List the OVAL definitions naming a CVE
*OvalApi* | [**listOvalByPackage**](docs/OvalApi.md#listovalbypackage) | **GET** /v1/oval/{family}/{release}/packages/{name} | List the OVAL definitions affecting a package


### Models

- [AdvisoryCves](docs/AdvisoryCves.md)
- [CiscoRecord](docs/CiscoRecord.md)
- [CpeEntry](docs/CpeEntry.md)
- [CpeMatch](docs/CpeMatch.md)
- [CpeSearchResult](docs/CpeSearchResult.md)
- [CpeVendorProduct](docs/CpeVendorProduct.md)
- [CveBatch](docs/CveBatch.md)
- [CveBatchRequest](docs/CveBatchRequest.md)
- [CveCert](docs/CveCert.md)
- [CveCpe](docs/CveCpe.md)
- [CveCvss2](docs/CveCvss2.md)
- [CveCvss3](docs/CveCvss3.md)
- [CveCvss40](docs/CveCvss40.md)
- [CveCwe](docs/CveCwe.md)
- [CveDescription](docs/CveDescription.md)
- [CveDetail](docs/CveDetail.md)
- [CveReference](docs/CveReference.md)
- [ErrorDetail](docs/ErrorDetail.md)
- [ErrorModel](docs/ErrorModel.md)
- [EuvdRecord](docs/EuvdRecord.md)
- [FortinetRecord](docs/FortinetRecord.md)
- [HealthStatus](docs/HealthStatus.md)
- [JvnRecord](docs/JvnRecord.md)
- [KbSupersededBy](docs/KbSupersededBy.md)
- [KbSupersedence](docs/KbSupersedence.md)
- [MitreContainer](docs/MitreContainer.md)
- [MitreKev](docs/MitreKev.md)
- [MitreMetric](docs/MitreMetric.md)
- [MitreProblemType](docs/MitreProblemType.md)
- [MitreProblemTypeDescription](docs/MitreProblemTypeDescription.md)
- [MitreProduct](docs/MitreProduct.md)
- [MitreProductVersion](docs/MitreProductVersion.md)
- [MitreProviderMetadata](docs/MitreProviderMetadata.md)
- [MitreRecord](docs/MitreRecord.md)
- [MitreSsvc](docs/MitreSsvc.md)
- [MsrcAcknowledgment](docs/MsrcAcknowledgment.md)
- [MsrcKb](docs/MsrcKb.md)
- [MsrcProduct](docs/MsrcProduct.md)
- [MsrcRevision](docs/MsrcRevision.md)
- [MsrcScoreSet](docs/MsrcScoreSet.md)
- [MsrcVulnerability](docs/MsrcVulnerability.md)
- [NvdCpe](docs/NvdCpe.md)
- [NvdRecord](docs/NvdRecord.md)
- [OvalAdvisory](docs/OvalAdvisory.md)
- [OvalAdvisoryCves](docs/OvalAdvisoryCves.md)
- [OvalBugzilla](docs/OvalBugzilla.md)
- [OvalCve](docs/OvalCve.md)
- [OvalDebian](docs/OvalDebian.md)
- [OvalDefinition](docs/OvalDefinition.md)
- [OvalDefinitions](docs/OvalDefinitions.md)
- [OvalPackage](docs/OvalPackage.md)
- [OvalReference](docs/OvalReference.md)
- [OvalResolution](docs/OvalResolution.md)
- [PageAdvisoryCves](docs/PageAdvisoryCves.md)
- [PageCpeEntry](docs/PageCpeEntry.md)
- [PageCpeVendorProduct](docs/PageCpeVendorProduct.md)
- [PageCveDetail](docs/PageCveDetail.md)
- [PageOvalAdvisoryCves](docs/PageOvalAdvisoryCves.md)
- [PageOvalDefinition](docs/PageOvalDefinition.md)
- [PageString](docs/PageString.md)
- [PaloaltoRecord](docs/PaloaltoRecord.md)
- [ReadyStatus](docs/ReadyStatus.md)
- [SourceList](docs/SourceList.md)
- [SourceStatus](docs/SourceStatus.md)
- [VulnCheckRecord](docs/VulnCheckRecord.md)

### Authorization

Endpoints do not require authorization.


## About

This TypeScript SDK client supports the [Fetch API](https://fetch.spec.whatwg.org/)
and is automatically generated by the
[OpenAPI Generator](https://openapi-generator.tech) project:

- API version: `0.1.0`
- Package version: `0.1.0`
- Generator version: `7.25.0`
- Build package: `org.openapitools.codegen.languages.TypeScriptFetchClientCodegen`

The generated npm module supports the following:

- Environments
  * Node.js
  * Webpack
  * Browserify
- Language levels
  * ES5 - you must have a Promises/A+ library installed
  * ES6
- Module systems
  * CommonJS
  * ES6 module system

For more information, please visit [https://github.com/d-bryan/vulnfeed](https://github.com/d-bryan/vulnfeed)

## Development

### Building

To build the TypeScript source code, you need to have Node.js and npm installed.
After cloning the repository, navigate to the project directory and run:

```bash
npm install
npm run build
```

### Publishing

Once you've built the package, you can publish it to npm:

```bash
npm publish
```

## License

[Apache-2.0](https://www.apache.org/licenses/LICENSE-2.0)
