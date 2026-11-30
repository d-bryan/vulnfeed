# NvdRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**certs** | [**List[CveCert]**](CveCert.md) |  | 
**cpes** | [**List[NvdCpe]**](NvdCpe.md) |  | 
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
from vulnfeed_sdk.models.nvd_record import NvdRecord

# TODO update the JSON string below
json = "{}"
# create an instance of NvdRecord from a JSON string
nvd_record_instance = NvdRecord.from_json(json)
# print the JSON string representation of the object
print(NvdRecord.to_json())

# convert the object into a dict
nvd_record_dict = nvd_record_instance.to_dict()
# create an instance of NvdRecord from a dict
nvd_record_from_dict = NvdRecord.from_dict(nvd_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


