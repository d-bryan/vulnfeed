
# JvnRecord


## Properties

Name | Type
------------ | -------------
`certs` | [Array&lt;CveCert&gt;](CveCert.md)
`cpes` | [Array&lt;CveCpe&gt;](CveCpe.md)
`cveId` | string
`cvss2` | [CveCvss2](CveCvss2.md)
`cvss3` | [CveCvss3](CveCvss3.md)
`jvnId` | string
`jvnLink` | string
`lastModifiedDate` | Date
`publishedDate` | Date
`references` | [Array&lt;CveReference&gt;](CveReference.md)
`summary` | string
`title` | string

## Example

```typescript
import type { JvnRecord } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "certs": null,
  "cpes": null,
  "cveId": null,
  "cvss2": null,
  "cvss3": null,
  "jvnId": null,
  "jvnLink": null,
  "lastModifiedDate": null,
  "publishedDate": null,
  "references": null,
  "summary": null,
  "title": null,
} satisfies JvnRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as JvnRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


