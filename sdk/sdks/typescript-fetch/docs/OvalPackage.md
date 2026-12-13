
# OvalPackage


## Properties

Name | Type
------------ | -------------
`arch` | string
`modularityLabel` | string
`name` | string
`notFixedYet` | boolean
`version` | string

## Example

```typescript
import type { OvalPackage } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "arch": null,
  "modularityLabel": null,
  "name": null,
  "notFixedYet": null,
  "version": null,
} satisfies OvalPackage

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as OvalPackage
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


