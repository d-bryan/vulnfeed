# MitreProblemTypeDescription


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cwe_id** | **str** |  | [optional] 
**description** | **str** |  | 
**lang** | **str** |  | [optional] 
**references** | [**List[CveReference]**](CveReference.md) |  | 
**type** | **str** | Such as CWE. | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_problem_type_description import MitreProblemTypeDescription

# TODO update the JSON string below
json = "{}"
# create an instance of MitreProblemTypeDescription from a JSON string
mitre_problem_type_description_instance = MitreProblemTypeDescription.from_json(json)
# print the JSON string representation of the object
print(MitreProblemTypeDescription.to_json())

# convert the object into a dict
mitre_problem_type_description_dict = mitre_problem_type_description_instance.to_dict()
# create an instance of MitreProblemTypeDescription from a dict
mitre_problem_type_description_from_dict = MitreProblemTypeDescription.from_dict(mitre_problem_type_description_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


