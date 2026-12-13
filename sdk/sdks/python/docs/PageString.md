# PageString


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | **List[str]** | Items on this page, in sort-key order. | 
**next_cursor** | **str** | Opaque cursor for the next page. Absent on the last page. | [optional] 

## Example

```python
from vulnfeed_sdk.models.page_string import PageString

# TODO update the JSON string below
json = "{}"
# create an instance of PageString from a JSON string
page_string_instance = PageString.from_json(json)
# print the JSON string representation of the object
print(PageString.to_json())

# convert the object into a dict
page_string_dict = page_string_instance.to_dict()
# create an instance of PageString from a dict
page_string_from_dict = PageString.from_dict(page_string_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


