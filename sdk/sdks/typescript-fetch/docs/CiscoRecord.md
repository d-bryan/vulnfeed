
# CiscoRecord


## Properties

Name | Type
------------ | -------------
`advisoryId` | string
`affected` | [Array&lt;CveCpe&gt;](CveCpe.md)
`bugIds` | Array&lt;string&gt;
`cveId` | string
`cweIds` | Array&lt;string&gt;
`firstPublished` | Date
`lastUpdated` | Date
`references` | [Array&lt;CveReference&gt;](CveReference.md)
`sir` | string
`summary` | string
`title` | string

## Example

```typescript
import type { CiscoRecord } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "advisoryId": null,
  "affected": null,
  "bugIds": null,
  "cveId": null,
  "cweIds": null,
  "firstPublished": null,
  "lastUpdated": null,
  "references": null,
  "sir": null,
  "summary": null,
  "title": null,
} satisfies CiscoRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CiscoRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


