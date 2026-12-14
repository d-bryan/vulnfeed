
# MitreProductVersion


## Properties

Name | Type
------------ | -------------
`lessThan` | string
`lessThanOrEqual` | string
`status` | string
`version` | string
`versionType` | string

## Example

```typescript
import type { MitreProductVersion } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "lessThan": null,
  "lessThanOrEqual": null,
  "status": null,
  "version": null,
  "versionType": null,
} satisfies MitreProductVersion

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MitreProductVersion
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


