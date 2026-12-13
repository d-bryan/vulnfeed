# CveCvss40


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**base_score** | **float** | CVSS v4.0 base score. | 
**base_severity** | **str** |  | [optional] 
**environmental_score** | **float** |  | [optional] 
**environmental_severity** | **str** |  | [optional] 
**source** | **str** | Who made the assessment, where the feed says. | [optional] 
**threat_score** | **float** |  | [optional] 
**threat_severity** | **str** |  | [optional] 
**type** | **str** | Primary or Secondary, where the feed says. | [optional] 
**vector_string** | **str** | CVSS v4.0 vector string. | 

## Example

```python
from vulnfeed_sdk.models.cve_cvss40 import CveCvss40

# TODO update the JSON string below
json = "{}"
# create an instance of CveCvss40 from a JSON string
cve_cvss40_instance = CveCvss40.from_json(json)
# print the JSON string representation of the object
print(CveCvss40.to_json())

# convert the object into a dict
cve_cvss40_dict = cve_cvss40_instance.to_dict()
# create an instance of CveCvss40 from a dict
cve_cvss40_from_dict = CveCvss40.from_dict(cve_cvss40_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


