# MitreMetric


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cvss_v2** | [**CveCvss2**](CveCvss2.md) |  | [optional] 
**cvss_v30** | [**CveCvss3**](CveCvss3.md) |  | [optional] 
**cvss_v31** | [**CveCvss3**](CveCvss3.md) |  | [optional] 
**cvss_v40** | [**CveCvss40**](CveCvss40.md) |  | [optional] 
**format** | **str** |  | [optional] 
**kev** | [**MitreKev**](MitreKev.md) |  | [optional] 
**ssvc** | [**MitreSsvc**](MitreSsvc.md) |  | [optional] 

## Example

```python
from vulnfeed_sdk.models.mitre_metric import MitreMetric

# TODO update the JSON string below
json = "{}"
# create an instance of MitreMetric from a JSON string
mitre_metric_instance = MitreMetric.from_json(json)
# print the JSON string representation of the object
print(MitreMetric.to_json())

# convert the object into a dict
mitre_metric_dict = mitre_metric_instance.to_dict()
# create an instance of MitreMetric from a dict
mitre_metric_from_dict = MitreMetric.from_dict(mitre_metric_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


