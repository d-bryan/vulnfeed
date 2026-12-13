# MitreContainer


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**affected** | [**List[MitreProduct]**](MitreProduct.md) |  | 
**container_type** | **str** | CNA or ADP. | 
**date_public** | **datetime** |  | [optional] 
**descriptions** | [**List[CveDescription]**](CveDescription.md) |  | 
**metrics** | [**List[MitreMetric]**](MitreMetric.md) |  | 
**problem_types** | [**List[MitreProblemType]**](MitreProblemType.md) |  | 
**provider_metadata** | [**MitreProviderMetadata**](MitreProviderMetadata.md) |  | 
**references** | [**List[CveReference]**](CveReference.md) |  | 
**title** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_container import MitreContainer

# TODO update the JSON string below
json = "{}"
# create an instance of MitreContainer from a JSON string
mitre_container_instance = MitreContainer.from_json(json)
# print the JSON string representation of the object
print(MitreContainer.to_json())

# convert the object into a dict
mitre_container_dict = mitre_container_instance.to_dict()
# create an instance of MitreContainer from a dict
mitre_container_from_dict = MitreContainer.from_dict(mitre_container_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


