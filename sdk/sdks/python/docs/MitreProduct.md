# MitreProduct


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cpes** | **List[str]** | CPE 2.3 strings the record lists. | 
**default_status** | **str** | Status of versions not listed: affected, unaffected or unknown. | [optional] 
**product** | **str** |  | [optional] 
**vendor** | **str** |  | [optional] 
**versions** | [**List[MitreProductVersion]**](MitreProductVersion.md) |  | 

## Example

```python
from vulnfeed_sdk.models.mitre_product import MitreProduct

# TODO update the JSON string below
json = "{}"
# create an instance of MitreProduct from a JSON string
mitre_product_instance = MitreProduct.from_json(json)
# print the JSON string representation of the object
print(MitreProduct.to_json())

# convert the object into a dict
mitre_product_dict = mitre_product_instance.to_dict()
# create an instance of MitreProduct from a dict
mitre_product_from_dict = MitreProduct.from_dict(mitre_product_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


