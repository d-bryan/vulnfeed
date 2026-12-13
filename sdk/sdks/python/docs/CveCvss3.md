# CveCvss3


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**attack_complexity** | **str** |  | [optional] 
**attack_vector** | **str** |  | [optional] 
**availability_impact** | **str** |  | [optional] 
**base_score** | **float** | CVSS v3.x base score. | 
**base_severity** | **str** |  | [optional] 
**confidentiality_impact** | **str** |  | [optional] 
**exploitability_score** | **float** |  | 
**impact_score** | **float** |  | 
**integrity_impact** | **str** |  | [optional] 
**privileges_required** | **str** |  | [optional] 
**scope** | **str** |  | [optional] 
**source** | **str** | Who made the assessment, where the feed says. | [optional] 
**type** | **str** | Primary or Secondary, where the feed says. | [optional] 
**user_interaction** | **str** |  | [optional] 
**vector_string** | **str** | CVSS v3.x vector string. | 

## Example

```python
from vulnfeed_sdk.models.cve_cvss3 import CveCvss3

# TODO update the JSON string below
json = "{}"
# create an instance of CveCvss3 from a JSON string
cve_cvss3_instance = CveCvss3.from_json(json)
# print the JSON string representation of the object
print(CveCvss3.to_json())

# convert the object into a dict
cve_cvss3_dict = cve_cvss3_instance.to_dict()
# create an instance of CveCvss3 from a dict
cve_cvss3_from_dict = CveCvss3.from_dict(cve_cvss3_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


