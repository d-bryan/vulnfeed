

# SourceStatus


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**enabled** | **Boolean** | Whether configuration enables the item. |  |
|**feed** | **String** | Feed, or OVAL family; absent where it does not apply. |  [optional] |
|**lastAttemptAt** | **OffsetDateTime** | When the last load finished, successfully or not. |  [optional] |
|**lastError** | **String** | The last load&#39;s error, when it failed. |  [optional] |
|**lastSuccessAt** | **OffsetDateTime** | When the last successful load finished. |  [optional] |
|**release** | **String** | Release; absent where it does not apply. |  [optional] |
|**source** | **String** | Source name, such as cve. |  |
|**status** | [**StatusEnum**](#StatusEnum) | Derived when read: disabled, never-loaded, unavailable (last load failed), stale (last success older than the stale threshold) or ok. |  |
|**upstreamVersion** | **String** | Upstream version of the data served: the data commit for msrc, the upstream library version for other sources. Absent when unknown. |  [optional] |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| DISABLED | &quot;disabled&quot; |
| NEVER_LOADED | &quot;never-loaded&quot; |
| OK | &quot;ok&quot; |
| STALE | &quot;stale&quot; |
| UNAVAILABLE | &quot;unavailable&quot; |
| UNKNOWN_DEFAULT_OPEN_API | &quot;unknown_default_open_api&quot; |



