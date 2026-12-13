
# NvdCpe


## Properties

Name | Type
------------ | -------------
`edition` | string
`envCpes` | [Array&lt;CveCpe&gt;](CveCpe.md)
`formattedString` | string
`language` | string
`other` | string
`part` | string
`product` | string
`softwareEdition` | string
`targetHw` | string
`targetSw` | string
`update` | string
`uri` | string
`vendor` | string
`version` | string
`versionEndExcluding` | string
`versionEndIncluding` | string
`versionStartExcluding` | string
`versionStartIncluding` | string
`wellFormedName` | string

## Example

```typescript
import type { NvdCpe } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "edition": null,
  "envCpes": null,
  "formattedString": null,
  "language": null,
  "other": null,
  "part": null,
  "product": null,
  "softwareEdition": null,
  "targetHw": null,
  "targetSw": null,
  "update": null,
  "uri": null,
  "vendor": null,
  "version": null,
  "versionEndExcluding": null,
  "versionEndIncluding": null,
  "versionStartExcluding": null,
  "versionStartIncluding": null,
  "wellFormedName": null,
} satisfies NvdCpe

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as NvdCpe
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


