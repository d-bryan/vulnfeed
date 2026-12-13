
# MitreProviderMetadata


## Properties

Name | Type
------------ | -------------
`dateUpdated` | Date
`orgId` | string
`shortName` | string

## Example

```typescript
import type { MitreProviderMetadata } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "dateUpdated": null,
  "orgId": null,
  "shortName": null,
} satisfies MitreProviderMetadata

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MitreProviderMetadata
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


