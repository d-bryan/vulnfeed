# CveCwe


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cwe_id** | **str** | CWE ID, such as CWE-79. | 
**source** | **str** | Who assigned it, where the feed says. | [optional] 
**type** | **str** | Primary or Secondary, where the feed says. | [optional] 

## Example

```python
from vulnfeed_sdk.models.cve_cwe import CveCwe

# TODO update the JSON string below
json = "{}"
# create an instance of CveCwe from a JSON string
cve_cwe_instance = CveCwe.from_json(json)
# print the JSON string representation of the object
print(CveCwe.to_json())

# convert the object into a dict
cve_cwe_dict = cve_cwe_instance.to_dict()
# create an instance of CveCwe from a dict
cve_cwe_from_dict = CveCwe.from_dict(cve_cwe_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


