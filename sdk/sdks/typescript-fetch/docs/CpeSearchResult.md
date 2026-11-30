
# CpeSearchResult


## Properties

Name | Type
------------ | -------------
`matches` | [Array&lt;CpeMatch&gt;](CpeMatch.md)

## Example

```typescript
import type { CpeSearchResult } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "matches": null,
} satisfies CpeSearchResult

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CpeSearchResult
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


