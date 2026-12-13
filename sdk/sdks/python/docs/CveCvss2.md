# CveCvss2


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**access_complexity** | **str** |  | [optional] 
**access_vector** | **str** |  | [optional] 
**authentication** | **str** |  | [optional] 
**availability_impact** | **str** |  | [optional] 
**base_score** | **float** | CVSS v2 base score. | 
**confidentiality_impact** | **str** |  | [optional] 
**exploitability_score** | **float** | Where the feed gives it. | [optional] 
**impact_score** | **float** | Where the feed gives it. | [optional] 
**integrity_impact** | **str** |  | [optional] 
**obtain_all_privilege** | **bool** | Where the feed gives it. | [optional] 
**obtain_other_privilege** | **bool** | Where the feed gives it. | [optional] 
**obtain_user_privilege** | **bool** | Where the feed gives it. | [optional] 
**severity** | **str** |  | [optional] 
**source** | **str** | Who made the assessment, where the feed says. | [optional] 
**type** | **str** | Primary or Secondary, where the feed says. | [optional] 
**user_interaction_required** | **bool** | Where the feed gives it. | [optional] 
**vector_string** | **str** | CVSS v2 vector string. | 

## Example

```python
from vulnfeed_sdk.models.cve_cvss2 import CveCvss2

# TODO update the JSON string below
json = "{}"
# create an instance of CveCvss2 from a JSON string
cve_cvss2_instance = CveCvss2.from_json(json)
# print the JSON string representation of the object
print(CveCvss2.to_json())

# convert the object into a dict
cve_cvss2_dict = cve_cvss2_instance.to_dict()
# create an instance of CveCvss2 from a dict
cve_cvss2_from_dict = CveCvss2.from_dict(cve_cvss2_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


