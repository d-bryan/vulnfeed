# PageCpeEntry


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | [**List[CpeEntry]**](CpeEntry.md) | Items on this page, in sort-key order. | 
**next_cursor** | **str** | Opaque cursor for the next page. Absent on the last page. | [optional] 

## Example

```python
from vulnfeed_sdk.models.page_cpe_entry import PageCpeEntry

# TODO update the JSON string below
json = "{}"
# create an instance of PageCpeEntry from a JSON string
page_cpe_entry_instance = PageCpeEntry.from_json(json)
# print the JSON string representation of the object
print(PageCpeEntry.to_json())

# convert the object into a dict
page_cpe_entry_dict = page_cpe_entry_instance.to_dict()
# create an instance of PageCpeEntry from a dict
page_cpe_entry_from_dict = PageCpeEntry.from_dict(page_cpe_entry_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


