# MitreProviderMetadata


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**date_updated** | **datetime** |  | [optional] 
**org_id** | **str** |  | [optional] 
**short_name** | **str** | Such as CISA-ADP. | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_provider_metadata import MitreProviderMetadata

# TODO update the JSON string below
json = "{}"
# create an instance of MitreProviderMetadata from a JSON string
mitre_provider_metadata_instance = MitreProviderMetadata.from_json(json)
# print the JSON string representation of the object
print(MitreProviderMetadata.to_json())

# convert the object into a dict
mitre_provider_metadata_dict = mitre_provider_metadata_instance.to_dict()
# create an instance of MitreProviderMetadata from a dict
mitre_provider_metadata_from_dict = MitreProviderMetadata.from_dict(mitre_provider_metadata_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


