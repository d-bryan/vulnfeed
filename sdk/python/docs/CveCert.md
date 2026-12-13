# CveCert


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**link** | **str** | The URL. | 
**title** | **str** |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.cve_cert import CveCert

# TODO update the JSON string below
json = "{}"
# create an instance of CveCert from a JSON string
cve_cert_instance = CveCert.from_json(json)
# print the JSON string representation of the object
print(CveCert.to_json())

# convert the object into a dict
cve_cert_dict = cve_cert_instance.to_dict()
# create an instance of CveCert from a dict
cve_cert_from_dict = CveCert.from_dict(cve_cert_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


