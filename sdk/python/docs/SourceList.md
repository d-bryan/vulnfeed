# SourceList


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | [**List[SourceStatus]**](SourceStatus.md) | One entry per configured item of every known source. | 

## Example

```python
from vulnfeed_sdk.models.source_list import SourceList

# TODO update the JSON string below
json = "{}"
# create an instance of SourceList from a JSON string
source_list_instance = SourceList.from_json(json)
# print the JSON string representation of the object
print(SourceList.to_json())

# convert the object into a dict
source_list_dict = source_list_instance.to_dict()
# create an instance of SourceList from a dict
source_list_from_dict = SourceList.from_dict(source_list_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


