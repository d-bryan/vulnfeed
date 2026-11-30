# KbSupersededBy


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**kb_ids** | **List[str]** | Every KB that supersedes this one, directly or through others, each once, in ascending numeric order. Never the KB itself. | 

## Example

```python
from vulnfeed_sdk.models.kb_superseded_by import KbSupersededBy

# TODO update the JSON string below
json = "{}"
# create an instance of KbSupersededBy from a JSON string
kb_superseded_by_instance = KbSupersededBy.from_json(json)
# print the JSON string representation of the object
print(KbSupersededBy.to_json())

# convert the object into a dict
kb_superseded_by_dict = kb_superseded_by_instance.to_dict()
# create an instance of KbSupersededBy from a dict
kb_superseded_by_from_dict = KbSupersededBy.from_dict(kb_superseded_by_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


