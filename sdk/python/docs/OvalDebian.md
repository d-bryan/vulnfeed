# OvalDebian


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**var_date** | **datetime** | The DSA&#39;s date, in RFC 3339; absent when the feed gives none. | [optional] 
**dsa** | **str** | The Debian Security Advisory, such as DSA-6182. | [optional] 
**more_info** | **str** | Debian&#39;s further information. | [optional] 

## Example

```python
from vulnfeed_sdk.models.oval_debian import OvalDebian

# TODO update the JSON string below
json = "{}"
# create an instance of OvalDebian from a JSON string
oval_debian_instance = OvalDebian.from_json(json)
# print the JSON string representation of the object
print(OvalDebian.to_json())

# convert the object into a dict
oval_debian_dict = oval_debian_instance.to_dict()
# create an instance of OvalDebian from a dict
oval_debian_from_dict = OvalDebian.from_dict(oval_debian_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


