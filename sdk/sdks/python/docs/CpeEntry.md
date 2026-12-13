# CpeEntry


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**deprecated** | **bool** | Whether the feed that lists this CPE marks it deprecated. | 
**formatted_string** | **str** | CPE 2.3 formatted string (cpe:2.3:...). | 
**uri** | **str** | CPE 2.2 URI binding (cpe:/...). listCveIds and listCvesByCpe take this form. | 

## Example

```python
from vulnfeed_sdk.models.cpe_entry import CpeEntry

# TODO update the JSON string below
json = "{}"
# create an instance of CpeEntry from a JSON string
cpe_entry_instance = CpeEntry.from_json(json)
# print the JSON string representation of the object
print(CpeEntry.to_json())

# convert the object into a dict
cpe_entry_dict = cpe_entry_instance.to_dict()
# create an instance of CpeEntry from a dict
cpe_entry_from_dict = CpeEntry.from_dict(cpe_entry_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


