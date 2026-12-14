# KbSupersedence


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**kb_id** | **str** | The superseded KB, digits only, such as 4503327. | 
**superseded_by** | [**KbSupersededBy**](KbSupersededBy.md) |  | 

## Example

```python
from vulnfeed_sdk.models.kb_supersedence import KbSupersedence

# TODO update the JSON string below
json = "{}"
# create an instance of KbSupersedence from a JSON string
kb_supersedence_instance = KbSupersedence.from_json(json)
# print the JSON string representation of the object
print(KbSupersedence.to_json())

# convert the object into a dict
kb_supersedence_dict = kb_supersedence_instance.to_dict()
# create an instance of KbSupersedence from a dict
kb_supersedence_from_dict = KbSupersedence.from_dict(kb_supersedence_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


