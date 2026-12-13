# PageOvalAdvisoryCves


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**items** | [**List[OvalAdvisoryCves]**](OvalAdvisoryCves.md) | Items on this page, in sort-key order. | 
**next_cursor** | **str** | Opaque cursor for the next page. Absent on the last page. | [optional] 

## Example

```python
from vulnfeed_sdk.models.page_oval_advisory_cves import PageOvalAdvisoryCves

# TODO update the JSON string below
json = "{}"
# create an instance of PageOvalAdvisoryCves from a JSON string
page_oval_advisory_cves_instance = PageOvalAdvisoryCves.from_json(json)
# print the JSON string representation of the object
print(PageOvalAdvisoryCves.to_json())

# convert the object into a dict
page_oval_advisory_cves_dict = page_oval_advisory_cves_instance.to_dict()
# create an instance of PageOvalAdvisoryCves from a dict
page_oval_advisory_cves_from_dict = PageOvalAdvisoryCves.from_dict(page_oval_advisory_cves_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


