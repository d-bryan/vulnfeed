# OvalDefinitions


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**definitions** | [**List[OvalDefinition]**](OvalDefinition.md) | The matching definitions of the release, each once, ordered by definitionId in byte order. | 

## Example

```python
from vulnfeed_sdk.models.oval_definitions import OvalDefinitions

# TODO update the JSON string below
json = "{}"
# create an instance of OvalDefinitions from a JSON string
oval_definitions_instance = OvalDefinitions.from_json(json)
# print the JSON string representation of the object
print(OvalDefinitions.to_json())

# convert the object into a dict
oval_definitions_dict = oval_definitions_instance.to_dict()
# create an instance of OvalDefinitions from a dict
oval_definitions_from_dict = OvalDefinitions.from_dict(oval_definitions_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


