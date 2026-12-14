# EuvdRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**aliases** | **List[str]** | Other IDs of the same vulnerability, CVE IDs among them. | 
**assigner** | **str** |  | [optional] 
**base_score** | **float** | Base score in the CVSS version given by baseScoreVersion. | 
**base_score_vector** | **str** |  | [optional] 
**base_score_version** | **str** |  | [optional] 
**date_published** | **datetime** |  | [optional] 
**date_updated** | **datetime** |  | [optional] 
**description** | **str** |  | [optional] 
**enisa_uuid** | **str** |  | [optional] 
**epss** | **float** | EPSS score as EUVD states it. | 
**euvd_id** | **str** | EUVD ID, such as EUVD-2024-0001. | 
**exploited_since** | **datetime** |  | [optional] 
**references** | [**List[CveReference]**](CveReference.md) |  | 

## Example

```python
from vulnfeed_sdk.models.euvd_record import EuvdRecord

# TODO update the JSON string below
json = "{}"
# create an instance of EuvdRecord from a JSON string
euvd_record_instance = EuvdRecord.from_json(json)
# print the JSON string representation of the object
print(EuvdRecord.to_json())

# convert the object into a dict
euvd_record_dict = euvd_record_instance.to_dict()
# create an instance of EuvdRecord from a dict
euvd_record_from_dict = EuvdRecord.from_dict(euvd_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


