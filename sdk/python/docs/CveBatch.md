# CveBatch


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cves** | [**List[CveDetail]**](CveDetail.md) | The known CVEs, in the order their IDs were first given. Unknown IDs are left out. | 

## Example

```python
from vulnfeed_sdk.models.cve_batch import CveBatch

# TODO update the JSON string below
json = "{}"
# create an instance of CveBatch from a JSON string
cve_batch_instance = CveBatch.from_json(json)
# print the JSON string representation of the object
print(CveBatch.to_json())

# convert the object into a dict
cve_batch_dict = cve_batch_instance.to_dict()
# create an instance of CveBatch from a dict
cve_batch_from_dict = CveBatch.from_dict(cve_batch_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


