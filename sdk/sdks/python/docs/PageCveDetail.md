# PageCveDetail


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | [**List[CveDetail]**](CveDetail.md) | Items on this page, in sort-key order. | 
**next_cursor** | **str** | Opaque cursor for the next page. Absent on the last page. | [optional] 

## Example

```python
from vulnfeed_sdk.models.page_cve_detail import PageCveDetail

# TODO update the JSON string below
json = "{}"
# create an instance of PageCveDetail from a JSON string
page_cve_detail_instance = PageCveDetail.from_json(json)
# print the JSON string representation of the object
print(PageCveDetail.to_json())

# convert the object into a dict
page_cve_detail_dict = page_cve_detail_instance.to_dict()
# create an instance of PageCveDetail from a dict
page_cve_detail_from_dict = PageCveDetail.from_dict(page_cve_detail_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


