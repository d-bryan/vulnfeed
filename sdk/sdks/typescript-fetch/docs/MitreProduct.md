
# MitreProduct


## Properties

Name | Type
------------ | -------------
`cpes` | Array&lt;string&gt;
`defaultStatus` | string
`product` | string
`vendor` | string
`versions` | [Array&lt;MitreProductVersion&gt;](MitreProductVersion.md)

## Example

```typescript
import type { MitreProduct } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "cpes": null,
  "defaultStatus": null,
  "product": null,
  "vendor": null,
  "versions": null,
} satisfies MitreProduct

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MitreProduct
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


