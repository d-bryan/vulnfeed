# CveDescription

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lang** | Pointer to **string** | Language code, such as en. | [optional] 
**Value** | **string** |  | 

## Methods

### NewCveDescription

`func NewCveDescription(value string, ) *CveDescription`

NewCveDescription instantiates a new CveDescription object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveDescriptionWithDefaults

`func NewCveDescriptionWithDefaults() *CveDescription`

NewCveDescriptionWithDefaults instantiates a new CveDescription object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLang

`func (o *CveDescription) GetLang() string`

GetLang returns the Lang field if non-nil, zero value otherwise.

### GetLangOk

`func (o *CveDescription) GetLangOk() (*string, bool)`

GetLangOk returns a tuple with the Lang field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLang

`func (o *CveDescription) SetLang(v string)`

SetLang sets Lang field to given value.

### HasLang

`func (o *CveDescription) HasLang() bool`

HasLang returns a boolean if a field has been set.

### GetValue

`func (o *CveDescription) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *CveDescription) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *CveDescription) SetValue(v string)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


