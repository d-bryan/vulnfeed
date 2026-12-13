
# MitreContainer


## Properties

Name | Type
------------ | -------------
`affected` | [Array&lt;MitreProduct&gt;](MitreProduct.md)
`containerType` | string
`datePublic` | Date
`descriptions` | [Array&lt;CveDescription&gt;](CveDescription.md)
`metrics` | [Array&lt;MitreMetric&gt;](MitreMetric.md)
`problemTypes` | [Array&lt;MitreProblemType&gt;](MitreProblemType.md)
`providerMetadata` | [MitreProviderMetadata](MitreProviderMetadata.md)
`references` | [Array&lt;CveReference&gt;](CveReference.md)
`title` | string

## Example

```typescript
import type { MitreContainer } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "affected": null,
  "containerType": null,
  "datePublic": null,
  "descriptions": null,
  "metrics": null,
  "problemTypes": null,
  "providerMetadata": null,
  "references": null,
  "title": null,
} satisfies MitreContainer

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MitreContainer
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


