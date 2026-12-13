# PaloaltoRecord


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**advisory_id** | **str** |  | 
**affected** | [**List[CveCpe]**](CveCpe.md) |  | 
**configurations** | **List[str]** | Configurations required to be vulnerable. | 
**cve_id** | **str** |  | 
**cvss3** | [**List[CveCvss3]**](CveCvss3.md) |  | 
**cvss40** | [**List[CveCvss40]**](CveCvss40.md) |  | 
**date_public** | **datetime** |  | [optional] 
**descriptions** | **List[str]** |  | 
**exploits** | **List[str]** |  | 
**impacts** | **List[str]** | CAPEC IDs, such as CAPEC-88. | 
**problem_types** | **List[str]** | CWE IDs, such as CWE-77. | 
**references** | [**List[CveReference]**](CveReference.md) |  | 
**solutions** | **List[str]** |  | 
**title** | **str** |  | [optional] 
**workarounds** | **List[str]** |  | 

## Example

```python
from vulnfeed_sdk.models.paloalto_record import PaloaltoRecord

# TODO update the JSON string below
json = "{}"
# create an instance of PaloaltoRecord from a JSON string
paloalto_record_instance = PaloaltoRecord.from_json(json)
# print the JSON string representation of the object
print(PaloaltoRecord.to_json())

# convert the object into a dict
paloalto_record_dict = paloalto_record_instance.to_dict()
# create an instance of PaloaltoRecord from a dict
paloalto_record_from_dict = PaloaltoRecord.from_dict(paloalto_record_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


