
# KbSupersedence


## Properties

Name | Type
------------ | -------------
`kbId` | string
`supersededBy` | [KbSupersededBy](KbSupersededBy.md)

## Example

```typescript
import type { KbSupersedence } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "kbId": null,
  "supersededBy": null,
} satisfies KbSupersedence

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as KbSupersedence
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


