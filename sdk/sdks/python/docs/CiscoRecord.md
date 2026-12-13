# CiscoRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**advisory_id** | **str** |  | 
**affected** | [**List[CveCpe]**](CveCpe.md) |  | 
**bug_ids** | **List[str]** | Cisco bug IDs. | 
**cve_id** | **str** |  | 
**cwe_ids** | **List[str]** | CWE IDs, such as CWE-79. | 
**first_published** | **datetime** |  | [optional] 
**last_updated** | **datetime** |  | [optional] 
**references** | [**List[CveReference]**](CveReference.md) |  | 
**sir** | **str** | Cisco&#39;s Security Impact Rating. | [optional] 
**summary** | **str** |  | [optional] 
**title** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.cisco_record import CiscoRecord

# TODO update the JSON string below
json = "{}"
# create an instance of CiscoRecord from a JSON string
cisco_record_instance = CiscoRecord.from_json(json)
# print the JSON string representation of the object
print(CiscoRecord.to_json())

# convert the object into a dict
cisco_record_dict = cisco_record_instance.to_dict()
# create an instance of CiscoRecord from a dict
cisco_record_from_dict = CiscoRecord.from_dict(cisco_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


