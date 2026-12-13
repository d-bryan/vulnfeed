
# OvalAdvisory


## Properties

Name | Type
------------ | -------------
`affectedCpes` | Array&lt;string&gt;
`affectedRepository` | string
`affectedResolutions` | [Array&lt;OvalResolution&gt;](OvalResolution.md)
`bugzillas` | [Array&lt;OvalBugzilla&gt;](OvalBugzilla.md)
`cves` | [Array&lt;OvalCve&gt;](OvalCve.md)
`issued` | Date
`severity` | string
`updated` | Date

## Example

```typescript
import type { OvalAdvisory } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "affectedCpes": null,
  "affectedRepository": null,
  "affectedResolutions": null,
  "bugzillas": null,
  "cves": null,
  "issued": null,
  "severity": null,
  "updated": null,
} satisfies OvalAdvisory

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as OvalAdvisory
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


