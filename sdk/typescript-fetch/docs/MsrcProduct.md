
# MsrcProduct


## Properties

Name | Type
------------ | -------------
`impact` | string
`kbs` | [Array&lt;MsrcKb&gt;](MsrcKb.md)
`name` | string
`productId` | string
`scoreSet` | [MsrcScoreSet](MsrcScoreSet.md)
`severity` | string

## Example

```typescript
import type { MsrcProduct } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "impact": null,
  "kbs": null,
  "name": null,
  "productId": null,
  "scoreSet": null,
  "severity": null,
} satisfies MsrcProduct

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MsrcProduct
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


