# CpeMatch


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**deprecated** | **bool** | Whether the feed that lists this CPE marks it deprecated. | 
**formatted_string** | **str** | CPE 2.3 formatted string (cpe:2.3:...). | 
**score** | **float** | Jaro similarity of title to the query, above 0 and at most 1. | 
**title** | **str** | The CPE&#39;s title, which the search compared. | 
**uri** | **str** | CPE 2.2 URI binding (cpe:/...). | 

## Example

```python
from vulnfeed_sdk.models.cpe_match import CpeMatch

# TODO update the JSON string below
json = "{}"
# create an instance of CpeMatch from a JSON string
cpe_match_instance = CpeMatch.from_json(json)
# print the JSON string representation of the object
print(CpeMatch.to_json())

# convert the object into a dict
cpe_match_dict = cpe_match_instance.to_dict()
# create an instance of CpeMatch from a dict
cpe_match_from_dict = CpeMatch.from_dict(cpe_match_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


