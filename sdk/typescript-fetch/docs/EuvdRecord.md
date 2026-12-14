
# EuvdRecord


## Properties

Name | Type
------------ | -------------
`aliases` | Array&lt;string&gt;
`assigner` | string
`baseScore` | number
`baseScoreVector` | string
`baseScoreVersion` | string
`datePublished` | Date
`dateUpdated` | Date
`description` | string
`enisaUuid` | string
`epss` | number
`euvdId` | string
`exploitedSince` | Date
`references` | [Array&lt;CveReference&gt;](CveReference.md)

## Example

```typescript
import type { EuvdRecord } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "aliases": null,
  "assigner": null,
  "baseScore": null,
  "baseScoreVector": null,
  "baseScoreVersion": null,
  "datePublished": null,
  "dateUpdated": null,
  "description": null,
  "enisaUuid": null,
  "epss": null,
  "euvdId": null,
  "exploitedSince": null,
  "references": null,
} satisfies EuvdRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as EuvdRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


