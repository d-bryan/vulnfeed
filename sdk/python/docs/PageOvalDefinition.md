# PageOvalDefinition


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | [**List[OvalDefinition]**](OvalDefinition.md) | Items on this page, in sort-key order. | 
**next_cursor** | **str** | Opaque cursor for the next page. Absent on the last page. | [optional] 

## Example

```python
from vulnfeed_sdk.models.page_oval_definition import PageOvalDefinition

# TODO update the JSON string below
json = "{}"
# create an instance of PageOvalDefinition from a JSON string
page_oval_definition_instance = PageOvalDefinition.from_json(json)
# print the JSON string representation of the object
print(PageOvalDefinition.to_json())

# convert the object into a dict
page_oval_definition_dict = page_oval_definition_instance.to_dict()
# create an instance of PageOvalDefinition from a dict
page_oval_definition_from_dict = PageOvalDefinition.from_dict(page_oval_definition_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


