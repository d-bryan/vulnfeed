
# MitreSsvc


## Properties

Name | Type
------------ | -------------
`automatable` | string
`exploitation` | string
`role` | string
`technicalImpact` | string
`timestamp` | Date
`version` | string

## Example

```typescript
import type { MitreSsvc } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "automatable": null,
  "exploitation": null,
  "role": null,
  "technicalImpact": null,
  "timestamp": null,
  "version": null,
} satisfies MitreSsvc

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MitreSsvc
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


