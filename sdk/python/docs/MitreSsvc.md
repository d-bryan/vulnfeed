# MitreSsvc


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**automatable** | **str** | yes or no. | [optional] 
**exploitation** | **str** | none, poc or active. | [optional] 
**role** | **str** |  | [optional] 
**technical_impact** | **str** | partial or total. | [optional] 
**timestamp** | **datetime** |  | [optional] 
**version** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_ssvc import MitreSsvc

# TODO update the JSON string below
json = "{}"
# create an instance of MitreSsvc from a JSON string
mitre_ssvc_instance = MitreSsvc.from_json(json)
# print the JSON string representation of the object
print(MitreSsvc.to_json())

# convert the object into a dict
mitre_ssvc_dict = mitre_ssvc_instance.to_dict()
# create an instance of MitreSsvc from a dict
mitre_ssvc_from_dict = MitreSsvc.from_dict(mitre_ssvc_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


