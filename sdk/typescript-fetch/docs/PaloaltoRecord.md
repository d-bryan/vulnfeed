
# PaloaltoRecord


## Properties

Name | Type
------------ | -------------
`advisoryId` | string
`affected` | [Array&lt;CveCpe&gt;](CveCpe.md)
`configurations` | Array&lt;string&gt;
`cveId` | string
`cvss3` | [Array&lt;CveCvss3&gt;](CveCvss3.md)
`cvss40` | [Array&lt;CveCvss40&gt;](CveCvss40.md)
`datePublic` | Date
`descriptions` | Array&lt;string&gt;
`exploits` | Array&lt;string&gt;
`impacts` | Array&lt;string&gt;
`problemTypes` | Array&lt;string&gt;
`references` | [Array&lt;CveReference&gt;](CveReference.md)
`solutions` | Array&lt;string&gt;
`title` | string
`workarounds` | Array&lt;string&gt;

## Example

```typescript
import type { PaloaltoRecord } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "advisoryId": null,
  "affected": null,
  "configurations": null,
  "cveId": null,
  "cvss3": null,
  "cvss40": null,
  "datePublic": null,
  "descriptions": null,
  "exploits": null,
  "impacts": null,
  "problemTypes": null,
  "references": null,
  "solutions": null,
  "title": null,
  "workarounds": null,
} satisfies PaloaltoRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PaloaltoRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


