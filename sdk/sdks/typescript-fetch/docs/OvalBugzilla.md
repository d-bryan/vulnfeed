
# OvalBugzilla


## Properties

Name | Type
------------ | -------------
`bugzillaId` | string
`title` | string
`url` | string

## Example

```typescript
import type { OvalBugzilla } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "bugzillaId": null,
  "title": null,
  "url": null,
} satisfies OvalBugzilla

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as OvalBugzilla
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


