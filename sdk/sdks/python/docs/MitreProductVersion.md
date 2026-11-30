# MitreProductVersion


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**less_than** | **str** |  | [optional] 
**less_than_or_equal** | **str** |  | [optional] 
**status** | **str** | affected, unaffected or unknown. | 
**version** | **str** |  | 
**version_type** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_product_version import MitreProductVersion

# TODO update the JSON string below
json = "{}"
# create an instance of MitreProductVersion from a JSON string
mitre_product_version_instance = MitreProductVersion.from_json(json)
# print the JSON string representation of the object
print(MitreProductVersion.to_json())

# convert the object into a dict
mitre_product_version_dict = mitre_product_version_instance.to_dict()
# create an instance of MitreProductVersion from a dict
mitre_product_version_from_dict = MitreProductVersion.from_dict(mitre_product_version_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


