
# VulnCheckRecord


## Properties

Name | Type
------------ | -------------
`certs` | [Array&lt;CveCert&gt;](CveCert.md)
`cpes` | [Array&lt;CveCpe&gt;](CveCpe.md)
`cveId` | string
`cvss2` | [Array&lt;CveCvss2&gt;](CveCvss2.md)
`cvss3` | [Array&lt;CveCvss3&gt;](CveCvss3.md)
`cvss40` | [Array&lt;CveCvss40&gt;](CveCvss40.md)
`cwes` | [Array&lt;CveCwe&gt;](CveCwe.md)
`descriptions` | [Array&lt;CveDescription&gt;](CveDescription.md)
`lastModifiedDate` | Date
`publishedDate` | Date
`references` | [Array&lt;CveReference&gt;](CveReference.md)

## Example

```typescript
import type { VulnCheckRecord } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "certs": null,
  "cpes": null,
  "cveId": null,
  "cvss2": null,
  "cvss3": null,
  "cvss40": null,
  "cwes": null,
  "descriptions": null,
  "lastModifiedDate": null,
  "publishedDate": null,
  "references": null,
} satisfies VulnCheckRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as VulnCheckRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


