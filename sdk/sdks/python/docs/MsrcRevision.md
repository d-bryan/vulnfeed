# MsrcRevision


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**var_date** | **str** | The revision date as published, with or without a trailing Z. | [optional] 
**description** | **str** | What changed. May hold HTML; do not render it unsanitized. | [optional] 
**number** | **str** | The revision number, such as 1.0. | [optional] 

## Example

```python
from vulnfeed_sdk.models.msrc_revision import MsrcRevision

# TODO update the JSON string below
json = "{}"
# create an instance of MsrcRevision from a JSON string
msrc_revision_instance = MsrcRevision.from_json(json)
# print the JSON string representation of the object
print(MsrcRevision.to_json())

# convert the object into a dict
msrc_revision_dict = msrc_revision_instance.to_dict()
# create an instance of MsrcRevision from a dict
msrc_revision_from_dict = MsrcRevision.from_dict(msrc_revision_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


