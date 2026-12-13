
# OvalCve


## Properties

Name | Type
------------ | -------------
`cveId` | string
`cvss2` | string
`cvss3` | string
`cwe` | string
`href` | string
`impact` | string
`_public` | string

## Example

```typescript
import type { OvalCve } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "cveId": null,
  "cvss2": null,
  "cvss3": null,
  "cwe": null,
  "href": null,
  "impact": null,
  "_public": null,
} satisfies OvalCve

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as OvalCve
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


