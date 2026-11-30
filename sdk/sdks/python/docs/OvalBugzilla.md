# OvalBugzilla


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**bugzilla_id** | **str** | The bug&#39;s ID. | [optional] 
**title** | **str** | The bug&#39;s title. | [optional] 
**url** | **str** | The bug&#39;s page. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_bugzilla import OvalBugzilla

# TODO update the JSON string below
json = "{}"
# create an instance of OvalBugzilla from a JSON string
oval_bugzilla_instance = OvalBugzilla.from_json(json)
# print the JSON string representation of the object
print(OvalBugzilla.to_json())

# convert the object into a dict
oval_bugzilla_dict = oval_bugzilla_instance.to_dict()
# create an instance of OvalBugzilla from a dict
oval_bugzilla_from_dict = OvalBugzilla.from_dict(oval_bugzilla_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


