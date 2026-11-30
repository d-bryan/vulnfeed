# CveBatchRequest


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cve_ids** | **List[str]** | 1 to 50 CVE IDs, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. A repeated ID is answered once. | 

## Example

```python
from vulnfeed_sdk.models.cve_batch_request import CveBatchRequest

# TODO update the JSON string below
json = "{}"
# create an instance of CveBatchRequest from a JSON string
cve_batch_request_instance = CveBatchRequest.from_json(json)
# print the JSON string representation of the object
print(CveBatchRequest.to_json())

# convert the object into a dict
cve_batch_request_dict = cve_batch_request_instance.to_dict()
# create an instance of CveBatchRequest from a dict
cve_batch_request_from_dict = CveBatchRequest.from_dict(cve_batch_request_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


