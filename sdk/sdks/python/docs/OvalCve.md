# OvalCve


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cve_id** | **str** | The CVE ID. | 
**cvss2** | **str** | CVSS v2 score and vector as the feed gives them. | [optional] 
**cvss3** | **str** | CVSS v3 score and vector as the feed gives them. | [optional] 
**cwe** | **str** | CWE ID as the feed gives it. | [optional] 
**href** | **str** | A link for the CVE. | [optional] 
**impact** | **str** | Impact as the feed gives it. | [optional] 
**public** | **str** | When the CVE was made public, as the feed gives it. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_cve import OvalCve

# TODO update the JSON string below
json = "{}"
# create an instance of OvalCve from a JSON string
oval_cve_instance = OvalCve.from_json(json)
# print the JSON string representation of the object
print(OvalCve.to_json())

# convert the object into a dict
oval_cve_dict = oval_cve_instance.to_dict()
# create an instance of OvalCve from a dict
oval_cve_from_dict = OvalCve.from_dict(oval_cve_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


