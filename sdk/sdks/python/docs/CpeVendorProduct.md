# CpeVendorProduct


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**product** | **str** | Product, as the CPE well-formed name stores it (special characters escaped with a backslash). | 
**vendor** | **str** | Vendor, as the CPE well-formed name stores it (special characters escaped with a backslash). | 

## Example

```python
from vulnfeed_sdk.models.cpe_vendor_product import CpeVendorProduct

# TODO update the JSON string below
json = "{}"
# create an instance of CpeVendorProduct from a JSON string
cpe_vendor_product_instance = CpeVendorProduct.from_json(json)
# print the JSON string representation of the object
print(CpeVendorProduct.to_json())

# convert the object into a dict
cpe_vendor_product_dict = cpe_vendor_product_instance.to_dict()
# create an instance of CpeVendorProduct from a dict
cpe_vendor_product_from_dict = CpeVendorProduct.from_dict(cpe_vendor_product_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


