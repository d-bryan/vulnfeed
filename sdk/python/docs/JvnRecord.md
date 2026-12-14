# JvnRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**certs** | [**List[CveCert]**](CveCert.md) |  | 
**cpes** | [**List[CveCpe]**](CveCpe.md) |  | 
**cve_id** | **str** |  | 
**cvss2** | [**CveCvss2**](CveCvss2.md) |  | [optional] 
**cvss3** | [**CveCvss3**](CveCvss3.md) |  | [optional] 
**jvn_id** | **str** | JVN iPedia ID, such as JVNDB-2024-000001. | 
**jvn_link** | **str** |  | [optional] 
**last_modified_date** | **datetime** |  | [optional] 
**published_date** | **datetime** |  | [optional] 
**references** | [**List[CveReference]**](CveReference.md) |  | 
**summary** | **str** |  | [optional] 
**title** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.jvn_record import JvnRecord

# TODO update the JSON string below
json = "{}"
# create an instance of JvnRecord from a JSON string
jvn_record_instance = JvnRecord.from_json(json)
# print the JSON string representation of the object
print(JvnRecord.to_json())

# convert the object into a dict
jvn_record_dict = jvn_record_instance.to_dict()
# create an instance of JvnRecord from a dict
jvn_record_from_dict = JvnRecord.from_dict(jvn_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


