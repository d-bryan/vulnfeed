# FortinetRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**advisory_id** | **str** |  | 
**advisory_url** | **str** |  | [optional] 
**cpes** | [**List[CveCpe]**](CveCpe.md) |  | 
**cve_id** | **str** |  | 
**cvss3** | [**CveCvss3**](CveCvss3.md) |  | [optional] 
**cwes** | **List[str]** | CWE IDs, such as CWE-787. | 
**descriptions** | **str** | The advisory&#39;s description text. | [optional] 
**last_modified_date** | **datetime** |  | [optional] 
**published_date** | **datetime** |  | [optional] 
**references** | [**List[CveReference]**](CveReference.md) |  | 
**summary** | **str** |  | [optional] 
**title** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.fortinet_record import FortinetRecord

# TODO update the JSON string below
json = "{}"
# create an instance of FortinetRecord from a JSON string
fortinet_record_instance = FortinetRecord.from_json(json)
# print the JSON string representation of the object
print(FortinetRecord.to_json())

# convert the object into a dict
fortinet_record_dict = fortinet_record_instance.to_dict()
# create an instance of FortinetRecord from a dict
fortinet_record_from_dict = FortinetRecord.from_dict(fortinet_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


