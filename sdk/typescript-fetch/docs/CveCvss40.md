
# CveCvss40


## Properties

Name | Type
------------ | -------------
`baseScore` | number
`baseSeverity` | string
`environmentalScore` | number
`environmentalSeverity` | string
`source` | string
`threatScore` | number
`threatSeverity` | string
`type` | string
`vectorString` | string

## Example

```typescript
import type { CveCvss40 } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "baseScore": null,
  "baseSeverity": null,
  "environmentalScore": null,
  "environmentalSeverity": null,
  "source": null,
  "threatScore": null,
  "threatSeverity": null,
  "type": null,
  "vectorString": null,
} satisfies CveCvss40

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CveCvss40
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


