# OvalAdvisory


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**affected_cpes** | **List[str]** | CPEs of the affected products. | 
**affected_repository** | **str** | The repository the fix is in, for Amazon Linux&#39;s extras and livepatch, such as amzn2extra-nginx1. | [optional] 
**affected_resolutions** | [**List[OvalResolution]**](OvalResolution.md) | Red Hat&#39;s resolution states, such as Will not fix, with their components. | 
**bugzillas** | [**List[OvalBugzilla]**](OvalBugzilla.md) | Bug reports the advisory names. | 
**cves** | [**List[OvalCve]**](OvalCve.md) | The CVEs the advisory names. A feed may list one more than once. | 
**issued** | **datetime** | When the advisory was issued, in RFC 3339; absent when the feed gives no date. | [optional] 
**severity** | **str** | Severity as the feed states it, such as Important or MODERATE. | [optional] 
**updated** | **datetime** | When the advisory was last updated, in RFC 3339; absent when the feed gives no date. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_advisory import OvalAdvisory

# TODO update the JSON string below
json = "{}"
# create an instance of OvalAdvisory from a JSON string
oval_advisory_instance = OvalAdvisory.from_json(json)
# print the JSON string representation of the object
print(OvalAdvisory.to_json())

# convert the object into a dict
oval_advisory_dict = oval_advisory_instance.to_dict()
# create an instance of OvalAdvisory from a dict
oval_advisory_from_dict = OvalAdvisory.from_dict(oval_advisory_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


