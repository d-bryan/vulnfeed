# VulnCheckRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**certs** | [**List[CveCert]**](CveCert.md) |  | 
**cpes** | [**List[CveCpe]**](CveCpe.md) |  | 
**cve_id** | **str** |  | 
**cvss2** | [**List[CveCvss2]**](CveCvss2.md) |  | 
**cvss3** | [**List[CveCvss3]**](CveCvss3.md) |  | 
**cvss40** | [**List[CveCvss40]**](CveCvss40.md) |  | 
**cwes** | [**List[CveCwe]**](CveCwe.md) |  | 
**descriptions** | [**List[CveDescription]**](CveDescription.md) |  | 
**last_modified_date** | **datetime** |  | [optional] 
**published_date** | **datetime** |  | [optional] 
**references** | [**List[CveReference]**](CveReference.md) |  | 

## Example

```python
from vulnfeed_sdk.models.vuln_check_record import VulnCheckRecord

# TODO update the JSON string below
json = "{}"
# create an instance of VulnCheckRecord from a JSON string
vuln_check_record_instance = VulnCheckRecord.from_json(json)
# print the JSON string representation of the object
print(VulnCheckRecord.to_json())

# convert the object into a dict
vuln_check_record_dict = vuln_check_record_instance.to_dict()
# create an instance of VulnCheckRecord from a dict
vuln_check_record_from_dict = VulnCheckRecord.from_dict(vuln_check_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


