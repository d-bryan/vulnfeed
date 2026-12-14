# OvalAdvisoryCves


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**advisory_id** | **str** | The advisory&#39;s ID, such as DSA-6182, USN-8174-1 or RHSA-2022:1728. | 
**cve_ids** | **List[str]** | The CVEs it fixes, each once, in numeric order (year, then number). | 

## Example

```python
from vulnfeed_sdk.models.oval_advisory_cves import OvalAdvisoryCves

# TODO update the JSON string below
json = "{}"
# create an instance of OvalAdvisoryCves from a JSON string
oval_advisory_cves_instance = OvalAdvisoryCves.from_json(json)
# print the JSON string representation of the object
print(OvalAdvisoryCves.to_json())

# convert the object into a dict
oval_advisory_cves_dict = oval_advisory_cves_instance.to_dict()
# create an instance of OvalAdvisoryCves from a dict
oval_advisory_cves_from_dict = OvalAdvisoryCves.from_dict(oval_advisory_cves_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


