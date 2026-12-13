# AdvisoryCves


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**advisory_id** | **str** | The advisory&#39;s ID, as its feed writes it. | 
**cve_ids** | **List[str]** | The CVE IDs the advisory covers, each once, in numeric order. An advisory that names no CVE is not listed. | 

## Example

```python
from vulnfeed_sdk.models.advisory_cves import AdvisoryCves

# TODO update the JSON string below
json = "{}"
# create an instance of AdvisoryCves from a JSON string
advisory_cves_instance = AdvisoryCves.from_json(json)
# print the JSON string representation of the object
print(AdvisoryCves.to_json())

# convert the object into a dict
advisory_cves_dict = advisory_cves_instance.to_dict()
# create an instance of AdvisoryCves from a dict
advisory_cves_from_dict = AdvisoryCves.from_dict(advisory_cves_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


