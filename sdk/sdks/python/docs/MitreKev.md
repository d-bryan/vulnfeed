# MitreKev


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**date_added** | **datetime** |  | [optional] 
**reference** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_kev import MitreKev

# TODO update the JSON string below
json = "{}"
# create an instance of MitreKev from a JSON string
mitre_kev_instance = MitreKev.from_json(json)
# print the JSON string representation of the object
print(MitreKev.to_json())

# convert the object into a dict
mitre_kev_dict = mitre_kev_instance.to_dict()
# create an instance of MitreKev from a dict
mitre_kev_from_dict = MitreKev.from_dict(mitre_kev_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


