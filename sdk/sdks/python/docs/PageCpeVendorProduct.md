# PageCpeVendorProduct


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | [**List[CpeVendorProduct]**](CpeVendorProduct.md) | Items on this page, in sort-key order. | 
**next_cursor** | **str** | Opaque cursor for the next page. Absent on the last page. | [optional] 

## Example

```python
from vulnfeed_sdk.models.page_cpe_vendor_product import PageCpeVendorProduct

# TODO update the JSON string below
json = "{}"
# create an instance of PageCpeVendorProduct from a JSON string
page_cpe_vendor_product_instance = PageCpeVendorProduct.from_json(json)
# print the JSON string representation of the object
print(PageCpeVendorProduct.to_json())

# convert the object into a dict
page_cpe_vendor_product_dict = page_cpe_vendor_product_instance.to_dict()
# create an instance of PageCpeVendorProduct from a dict
page_cpe_vendor_product_from_dict = PageCpeVendorProduct.from_dict(page_cpe_vendor_product_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


