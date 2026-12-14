# OvalDefinition


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**advisory** | [**OvalAdvisory**](OvalAdvisory.md) |  | 
**affected_packages** | [**List[OvalPackage]**](OvalPackage.md) | The packages the definition affects. Version comparison is left to the client (OOS-001). | 
**debian** | [**OvalDebian**](OvalDebian.md) |  | [optional] 
**definition_id** | **str** | The definition&#39;s ID in its feed, such as oval:org.debian:def:1234 or ALAS2023-2026-1710. | 
**description** | **str** | The definition&#39;s description as published. | [optional] 
**references** | [**List[OvalReference]**](OvalReference.md) | The definition&#39;s references. | 
**title** | **str** | The definition&#39;s title. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_definition import OvalDefinition

# TODO update the JSON string below
json = "{}"
# create an instance of OvalDefinition from a JSON string
oval_definition_instance = OvalDefinition.from_json(json)
# print the JSON string representation of the object
print(OvalDefinition.to_json())

# convert the object into a dict
oval_definition_dict = oval_definition_instance.to_dict()
# create an instance of OvalDefinition from a dict
oval_definition_from_dict = OvalDefinition.from_dict(oval_definition_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


