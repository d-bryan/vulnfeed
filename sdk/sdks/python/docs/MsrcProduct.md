# MsrcProduct


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**impact** | **str** | The impact on this product, such as Remote Code Execution. | [optional] 
**kbs** | [**List[MsrcKb]**](MsrcKb.md) | The updates that fix the vulnerability for this product. | 
**name** | **str** | The product&#39;s name. | 
**product_id** | **str** | Microsoft&#39;s product ID. | [optional] 
**score_set** | [**MsrcScoreSet**](MsrcScoreSet.md) |  | [optional] 
**severity** | **str** | The severity for this product, such as Critical. | [optional] 

## Example

```python
from vulnfeed_sdk.models.msrc_product import MsrcProduct

# TODO update the JSON string below
json = "{}"
# create an instance of MsrcProduct from a JSON string
msrc_product_instance = MsrcProduct.from_json(json)
# print the JSON string representation of the object
print(MsrcProduct.to_json())

# convert the object into a dict
msrc_product_dict = msrc_product_instance.to_dict()
# create an instance of MsrcProduct from a dict
msrc_product_from_dict = MsrcProduct.from_dict(msrc_product_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


