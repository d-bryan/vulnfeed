# CpeSearchResult


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**matches** | [**List[CpeMatch]**](CpeMatch.md) | Matches by score descending, then title, then uri. | 

## Example

```python
from vulnfeed_sdk.models.cpe_search_result import CpeSearchResult

# TODO update the JSON string below
json = "{}"
# create an instance of CpeSearchResult from a JSON string
cpe_search_result_instance = CpeSearchResult.from_json(json)
# print the JSON string representation of the object
print(CpeSearchResult.to_json())

# convert the object into a dict
cpe_search_result_dict = cpe_search_result_instance.to_dict()
# create an instance of CpeSearchResult from a dict
cpe_search_result_from_dict = CpeSearchResult.from_dict(cpe_search_result_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


