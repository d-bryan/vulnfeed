# OvalPackage


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**arch** | **str** | The architecture, for Amazon Linux, Oracle Linux and Fedora. | [optional] 
**modularity_label** | **str** | The module stream, for Red Hat 8 and later. | [optional] 
**name** | **str** | The package name. | 
**not_fixed_yet** | **bool** | True when no fix is released. For Ubuntu this includes packages Canonical says might be affected. | 
**version** | **str** | The version that fixes the definition: versions earlier than it are affected. Absent when no fix exists. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_package import OvalPackage

# TODO update the JSON string below
json = "{}"
# create an instance of OvalPackage from a JSON string
oval_package_instance = OvalPackage.from_json(json)
# print the JSON string representation of the object
print(OvalPackage.to_json())

# convert the object into a dict
oval_package_dict = oval_package_instance.to_dict()
# create an instance of OvalPackage from a dict
oval_package_from_dict = OvalPackage.from_dict(oval_package_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


