# OvalResolution


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**components** | **List[str]** | The packages in that state. | 
**state** | **str** | The resolution state, such as Affected or Will not fix. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_resolution import OvalResolution

# TODO update the JSON string below
json = "{}"
# create an instance of OvalResolution from a JSON string
oval_resolution_instance = OvalResolution.from_json(json)
# print the JSON string representation of the object
print(OvalResolution.to_json())

# convert the object into a dict
oval_resolution_dict = oval_resolution_instance.to_dict()
# create an instance of OvalResolution from a dict
oval_resolution_from_dict = OvalResolution.from_dict(oval_resolution_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


