
# MitreProblemTypeDescription


## Properties

Name | Type
------------ | -------------
`cweId` | string
`description` | string
`lang` | string
`references` | [Array&lt;CveReference&gt;](CveReference.md)
`type` | string

## Example

```typescript
import type { MitreProblemTypeDescription } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "cweId": null,
  "description": null,
  "lang": null,
  "references": null,
  "type": null,
} satisfies MitreProblemTypeDescription

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MitreProblemTypeDescription
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


