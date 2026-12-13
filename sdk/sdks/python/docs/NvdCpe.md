# NvdCpe


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**edition** | **str** |  | [optional] 
**env_cpes** | [**List[CveCpe]**](CveCpe.md) | Environmental (not vulnerable) CPEs of the same configuration. | 
**formatted_string** | **str** | CPE 2.3 formatted string (cpe:2.3:...). | [optional] 
**language** | **str** |  | [optional] 
**other** | **str** |  | [optional] 
**part** | **str** |  | [optional] 
**product** | **str** |  | [optional] 
**software_edition** | **str** |  | [optional] 
**target_hw** | **str** |  | [optional] 
**target_sw** | **str** |  | [optional] 
**update** | **str** |  | [optional] 
**uri** | **str** | CPE 2.2 URI binding (cpe:/...). | [optional] 
**vendor** | **str** |  | [optional] 
**version** | **str** |  | [optional] 
**version_end_excluding** | **str** |  | [optional] 
**version_end_including** | **str** |  | [optional] 
**version_start_excluding** | **str** |  | [optional] 
**version_start_including** | **str** |  | [optional] 
**well_formed_name** | **str** | CPE well-formed name. | [optional] 

## Example

```python
from vulnfeed_sdk.models.nvd_cpe import NvdCpe

# TODO update the JSON string below
json = "{}"
# create an instance of NvdCpe from a JSON string
nvd_cpe_instance = NvdCpe.from_json(json)
# print the JSON string representation of the object
print(NvdCpe.to_json())

# convert the object into a dict
nvd_cpe_dict = nvd_cpe_instance.to_dict()
# create an instance of NvdCpe from a dict
nvd_cpe_from_dict = NvdCpe.from_dict(nvd_cpe_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


