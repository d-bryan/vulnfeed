
# CveCvss3


## Properties

Name | Type
------------ | -------------
`attackComplexity` | string
`attackVector` | string
`availabilityImpact` | string
`baseScore` | number
`baseSeverity` | string
`confidentialityImpact` | string
`exploitabilityScore` | number
`impactScore` | number
`integrityImpact` | string
`privilegesRequired` | string
`scope` | string
`source` | string
`type` | string
`userInteraction` | string
`vectorString` | string

## Example

```typescript
import type { CveCvss3 } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "attackComplexity": null,
  "attackVector": null,
  "availabilityImpact": null,
  "baseScore": null,
  "baseSeverity": null,
  "confidentialityImpact": null,
  "exploitabilityScore": null,
  "impactScore": null,
  "integrityImpact": null,
  "privilegesRequired": null,
  "scope": null,
  "source": null,
  "type": null,
  "userInteraction": null,
  "vectorString": null,
} satisfies CveCvss3

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CveCvss3
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


