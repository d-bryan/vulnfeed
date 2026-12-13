# SourceStatus


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**enabled** | **bool** | Whether configuration enables the item. | 
**feed** | **str** | Feed, or OVAL family; absent where it does not apply. | [optional] 
**last_attempt_at** | **datetime** | When the last load finished, successfully or not. | [optional] 
**last_error** | **str** | The last load&#39;s error, when it failed. | [optional] 
**last_success_at** | **datetime** | When the last successful load finished. | [optional] 
**release** | **str** | Release; absent where it does not apply. | [optional] 
**source** | **str** | Source name, such as cve. | 
**status** | **str** | Derived when read: disabled, never-loaded, unavailable (last load failed), stale (last success older than the stale threshold) or ok. | 
**upstream_version** | **str** | Upstream version of the data served: the data commit for msrc, the upstream library version for other sources. Absent when unknown. | [optional] 

## Example

```python
from vulnfeed_sdk.models.source_status import SourceStatus

# TODO update the JSON string below
json = "{}"
# create an instance of SourceStatus from a JSON string
source_status_instance = SourceStatus.from_json(json)
# print the JSON string representation of the object
print(SourceStatus.to_json())

# convert the object into a dict
source_status_dict = source_status_instance.to_dict()
# create an instance of SourceStatus from a dict
source_status_from_dict = SourceStatus.from_dict(source_status_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


