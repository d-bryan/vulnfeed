# MsrcAcknowledgment


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**name** | **str** | Who is credited, as published. May hold HTML; do not render it unsanitized. | [optional] 
**url** | **str** | A link for the credit. | [optional] 

## Example

```python
from vulnfeed_sdk.models.msrc_acknowledgment import MsrcAcknowledgment

# TODO update the JSON string below
json = "{}"
# create an instance of MsrcAcknowledgment from a JSON string
msrc_acknowledgment_instance = MsrcAcknowledgment.from_json(json)
# print the JSON string representation of the object
print(MsrcAcknowledgment.to_json())

# convert the object into a dict
msrc_acknowledgment_dict = msrc_acknowledgment_instance.to_dict()
# create an instance of MsrcAcknowledgment from a dict
msrc_acknowledgment_from_dict = MsrcAcknowledgment.from_dict(msrc_acknowledgment_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


