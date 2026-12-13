# MitreProblemType


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**descriptions** | [**List[MitreProblemTypeDescription]**](MitreProblemTypeDescription.md) |  | 

## Example

```python
from vulnfeed_sdk.models.mitre_problem_type import MitreProblemType

# TODO update the JSON string below
json = "{}"
# create an instance of MitreProblemType from a JSON string
mitre_problem_type_instance = MitreProblemType.from_json(json)
# print the JSON string representation of the object
print(MitreProblemType.to_json())

# convert the object into a dict
mitre_problem_type_dict = mitre_problem_type_instance.to_dict()
# create an instance of MitreProblemType from a dict
mitre_problem_type_from_dict = MitreProblemType.from_dict(mitre_problem_type_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


