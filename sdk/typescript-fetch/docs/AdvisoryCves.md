
# AdvisoryCves


## Properties

Name | Type
------------ | -------------
`advisoryId` | string
`cveIds` | Array&lt;string&gt;

## Example

```typescript
import type { AdvisoryCves } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "advisoryId": cisco-sa-asaftd-websrvs-dos-X8gNucD2,
  "cveIds": null,
} satisfies AdvisoryCves

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AdvisoryCves
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


