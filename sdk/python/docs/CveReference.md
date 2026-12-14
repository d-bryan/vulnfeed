# CveReference


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**link** | **str** | The URL. | 
**name** | **str** |  | [optional] 
**source** | **str** |  | [optional] 
**tags** | **str** | The feed&#39;s tags, as one string. | [optional] 

## Example

```python
from vulnfeed_sdk.models.cve_reference import CveReference

# TODO update the JSON string below
json = "{}"
# create an instance of CveReference from a JSON string
cve_reference_instance = CveReference.from_json(json)
# print the JSON string representation of the object
print(CveReference.to_json())

# convert the object into a dict
cve_reference_dict = cve_reference_instance.to_dict()
# create an instance of CveReference from a dict
cve_reference_from_dict = CveReference.from_dict(cve_reference_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


