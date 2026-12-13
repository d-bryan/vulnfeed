# CveDetail


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cisco** | [**List[CiscoRecord]**](CiscoRecord.md) | Records from Cisco security advisories. | 
**cve_id** | **str** | The CVE ID, such as CVE-2024-3400. | 
**euvd** | [**List[EuvdRecord]**](EuvdRecord.md) | Records from ENISA&#39;s EUVD. | 
**fortinet** | [**List[FortinetRecord]**](FortinetRecord.md) | Records from FortiGuard PSIRT advisories. | 
**jvn** | [**List[JvnRecord]**](JvnRecord.md) | Records from JVN iPedia. | 
**mitre** | [**List[MitreRecord]**](MitreRecord.md) | Records from the CVE Program&#39;s cvelistV5 (core subset). | 
**nvd** | [**List[NvdRecord]**](NvdRecord.md) | Records from the NVD feed. | 
**paloalto** | [**List[PaloaltoRecord]**](PaloaltoRecord.md) | Records from Palo Alto Networks security advisories. | 
**vulncheck** | [**List[VulnCheckRecord]**](VulnCheckRecord.md) | Records from VulnCheck&#39;s NVD++ feed. | 

## Example

```python
from vulnfeed_sdk.models.cve_detail import CveDetail

# TODO update the JSON string below
json = "{}"
# create an instance of CveDetail from a JSON string
cve_detail_instance = CveDetail.from_json(json)
# print the JSON string representation of the object
print(CveDetail.to_json())

# convert the object into a dict
cve_detail_dict = cve_detail_instance.to_dict()
# create an instance of CveDetail from a dict
cve_detail_from_dict = CveDetail.from_dict(cve_detail_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


