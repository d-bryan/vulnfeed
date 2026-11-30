
# CveDetail


## Properties

Name | Type
------------ | -------------
`cisco` | [Array&lt;CiscoRecord&gt;](CiscoRecord.md)
`cveId` | string
`euvd` | [Array&lt;EuvdRecord&gt;](EuvdRecord.md)
`fortinet` | [Array&lt;FortinetRecord&gt;](FortinetRecord.md)
`jvn` | [Array&lt;JvnRecord&gt;](JvnRecord.md)
`mitre` | [Array&lt;MitreRecord&gt;](MitreRecord.md)
`nvd` | [Array&lt;NvdRecord&gt;](NvdRecord.md)
`paloalto` | [Array&lt;PaloaltoRecord&gt;](PaloaltoRecord.md)
`vulncheck` | [Array&lt;VulnCheckRecord&gt;](VulnCheckRecord.md)

## Example

```typescript
import type { CveDetail } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "cisco": null,
  "cveId": null,
  "euvd": null,
  "fortinet": null,
  "jvn": null,
  "mitre": null,
  "nvd": null,
  "paloalto": null,
  "vulncheck": null,
} satisfies CveDetail

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CveDetail
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


