
# CveReference


## Properties

Name | Type
------------ | -------------
`link` | string
`name` | string
`source` | string
`tags` | string

## Example

```typescript
import type { CveReference } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "link": null,
  "name": null,
  "source": null,
  "tags": null,
} satisfies CveReference

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CveReference
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


