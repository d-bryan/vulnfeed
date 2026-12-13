# CveDescription


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**lang** | **str** | Language code, such as en. | [optional] 
**value** | **str** |  | 

## Example

```python
from vulnfeed_sdk.models.cve_description import CveDescription

# TODO update the JSON string below
json = "{}"
# create an instance of CveDescription from a JSON string
cve_description_instance = CveDescription.from_json(json)
# print the JSON string representation of the object
print(CveDescription.to_json())

# convert the object into a dict
cve_description_dict = cve_description_instance.to_dict()
# create an instance of CveDescription from a dict
cve_description_from_dict = CveDescription.from_dict(cve_description_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


