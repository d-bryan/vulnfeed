# MsrcScoreSet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**base_score** | **str** | CVSS base score as published, such as \&quot;9.8\&quot;. | [optional] 
**temporal_score** | **str** | CVSS temporal score as published. | [optional] 
**vector** | **str** | CVSS vector string. | [optional] 

## Example

```python
from vulnfeed_sdk.models.msrc_score_set import MsrcScoreSet

# TODO update the JSON string below
json = "{}"
# create an instance of MsrcScoreSet from a JSON string
msrc_score_set_instance = MsrcScoreSet.from_json(json)
# print the JSON string representation of the object
print(MsrcScoreSet.to_json())

# convert the object into a dict
msrc_score_set_dict = msrc_score_set_instance.to_dict()
# create an instance of MsrcScoreSet from a dict
msrc_score_set_from_dict = MsrcScoreSet.from_dict(msrc_score_set_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


