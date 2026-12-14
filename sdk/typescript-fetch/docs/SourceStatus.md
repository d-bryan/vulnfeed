
# SourceStatus


## Properties

Name | Type
------------ | -------------
`enabled` | boolean
`feed` | string
`lastAttemptAt` | Date
`lastError` | string
`lastSuccessAt` | Date
`release` | string
`source` | string
`status` | string
`upstreamVersion` | string

## Example

```typescript
import type { SourceStatus } from '@d-bryan/vulnfeed-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "enabled": null,
  "feed": null,
  "lastAttemptAt": null,
  "lastError": null,
  "lastSuccessAt": null,
  "release": null,
  "source": null,
  "status": null,
  "upstreamVersion": null,
} satisfies SourceStatus

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as SourceStatus
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


