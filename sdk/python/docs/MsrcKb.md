# MsrcKb


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**article** | **str** | The KB article number, such as 5040442, or a label such as Release Notes. | 
**article_url** | **str** | The KB article&#39;s page. | [optional] 
**download_url** | **str** | Where to download the update. | [optional] 
**fixed_build** | **str** | The first build that has the fix. | [optional] 
**restart_required** | **str** | Whether installing it needs a restart, as published. | [optional] 
**sub_type** | **str** | The kind of update, such as Security Update. | [optional] 

## Example

```python
from vulnfeed_sdk.models.msrc_kb import MsrcKb

# TODO update the JSON string below
json = "{}"
# create an instance of MsrcKb from a JSON string
msrc_kb_instance = MsrcKb.from_json(json)
# print the JSON string representation of the object
print(MsrcKb.to_json())

# convert the object into a dict
msrc_kb_dict = msrc_kb_instance.to_dict()
# create an instance of MsrcKb from a dict
msrc_kb_from_dict = MsrcKb.from_dict(msrc_kb_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


