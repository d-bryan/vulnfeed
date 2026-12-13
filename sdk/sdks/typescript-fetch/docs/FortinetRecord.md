
# FortinetRecord


## Properties

Name | Type
------------ | -------------
`advisoryId` | string
`advisoryUrl` | string
`cpes` | [Array&lt;CveCpe&gt;](CveCpe.md)
`cveId` | string
`cvss3` | [CveCvss3](CveCvss3.md)
`cwes` | Array&lt;string&gt;
`descriptions` | string
`lastModifiedDate` | Date
`publishedDate` | Date
`references` | [Array&lt;CveReference&gt;](CveReference.md)
`summary` | string
`title` | string

## Example

```typescript
import type { FortinetRecord } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "advisoryId": null,
  "advisoryUrl": null,
  "cpes": null,
  "cveId": null,
  "cvss3": null,
  "cwes": null,
  "descriptions": null,
  "lastModifiedDate": null,
  "publishedDate": null,
  "references": null,
  "summary": null,
  "title": null,
} satisfies FortinetRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as FortinetRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


