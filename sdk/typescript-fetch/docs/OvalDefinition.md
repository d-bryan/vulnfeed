
# OvalDefinition


## Properties

Name | Type
------------ | -------------
`advisory` | [OvalAdvisory](OvalAdvisory.md)
`affectedPackages` | [Array&lt;OvalPackage&gt;](OvalPackage.md)
`debian` | [OvalDebian](OvalDebian.md)
`definitionId` | string
`description` | string
`references` | [Array&lt;OvalReference&gt;](OvalReference.md)
`title` | string

## Example

```typescript
import type { OvalDefinition } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "advisory": null,
  "affectedPackages": null,
  "debian": null,
  "definitionId": null,
  "description": null,
  "references": null,
  "title": null,
} satisfies OvalDefinition

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as OvalDefinition
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


