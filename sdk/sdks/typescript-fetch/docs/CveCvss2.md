
# CveCvss2


## Properties

Name | Type
------------ | -------------
`accessComplexity` | string
`accessVector` | string
`authentication` | string
`availabilityImpact` | string
`baseScore` | number
`confidentialityImpact` | string
`exploitabilityScore` | number
`impactScore` | number
`integrityImpact` | string
`obtainAllPrivilege` | boolean
`obtainOtherPrivilege` | boolean
`obtainUserPrivilege` | boolean
`severity` | string
`source` | string
`type` | string
`userInteractionRequired` | boolean
`vectorString` | string

## Example

```typescript
import type { CveCvss2 } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "accessComplexity": null,
  "accessVector": null,
  "authentication": null,
  "availabilityImpact": null,
  "baseScore": null,
  "confidentialityImpact": null,
  "exploitabilityScore": null,
  "impactScore": null,
  "integrityImpact": null,
  "obtainAllPrivilege": null,
  "obtainOtherPrivilege": null,
  "obtainUserPrivilege": null,
  "severity": null,
  "source": null,
  "type": null,
  "userInteractionRequired": null,
  "vectorString": null,
} satisfies CveCvss2

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CveCvss2
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


