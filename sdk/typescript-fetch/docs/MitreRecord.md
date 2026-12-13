
# MitreRecord


## Properties

Name | Type
------------ | -------------
`assignerOrgId` | string
`assignerShortName` | string
`containers` | [Array&lt;MitreContainer&gt;](MitreContainer.md)
`cveId` | string
`datePublished` | Date
`dateRejected` | Date
`dateReserved` | Date
`dateUpdated` | Date
`state` | string

## Example

```typescript
import type { MitreRecord } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "assignerOrgId": null,
  "assignerShortName": null,
  "containers": null,
  "cveId": null,
  "datePublished": null,
  "dateRejected": null,
  "dateReserved": null,
  "dateUpdated": null,
  "state": null,
} satisfies MitreRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MitreRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


