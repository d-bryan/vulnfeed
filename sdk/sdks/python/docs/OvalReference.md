# OvalReference


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ref_id** | **str** | The ID at that source. | [optional] 
**ref_url** | **str** | A link for the reference. | [optional] 
**source** | **str** | The reference&#39;s source, such as CVE, RHSA or USN. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_reference import OvalReference

# TODO update the JSON string below
json = "{}"
# create an instance of OvalReference from a JSON string
oval_reference_instance = OvalReference.from_json(json)
# print the JSON string representation of the object
print(OvalReference.to_json())

# convert the object into a dict
oval_reference_dict = oval_reference_instance.to_dict()
# create an instance of OvalReference from a dict
oval_reference_from_dict = OvalReference.from_dict(oval_reference_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


