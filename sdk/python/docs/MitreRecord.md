# MitreRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**assigner_org_id** | **str** |  | [optional] 
**assigner_short_name** | **str** |  | [optional] 
**containers** | [**List[MitreContainer]**](MitreContainer.md) | The CNA container and any ADP containers, such as CISA&#39;s. | 
**cve_id** | **str** |  | 
**date_published** | **datetime** |  | [optional] 
**date_rejected** | **datetime** |  | [optional] 
**date_reserved** | **datetime** |  | [optional] 
**date_updated** | **datetime** |  | [optional] 
**state** | **str** | PUBLISHED or REJECTED. | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_record import MitreRecord

# TODO update the JSON string below
json = "{}"
# create an instance of MitreRecord from a JSON string
mitre_record_instance = MitreRecord.from_json(json)
# print the JSON string representation of the object
print(MitreRecord.to_json())

# convert the object into a dict
mitre_record_dict = mitre_record_instance.to_dict()
# create an instance of MitreRecord from a dict
mitre_record_from_dict = MitreRecord.from_dict(mitre_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


