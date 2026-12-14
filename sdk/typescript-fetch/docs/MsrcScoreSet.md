
# MsrcScoreSet


## Properties

Name | Type
------------ | -------------
`baseScore` | string
`temporalScore` | string
`vector` | string

## Example

```typescript
import type { MsrcScoreSet } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "baseScore": null,
  "temporalScore": null,
  "vector": null,
} satisfies MsrcScoreSet

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MsrcScoreSet
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


