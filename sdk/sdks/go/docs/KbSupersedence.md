# KbSupersedence

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**KbId** | **string** | The superseded KB, digits only, such as 4503327. | 
**SupersededBy** | [**KbSupersededBy**](KbSupersededBy.md) |  | 

## Methods

### NewKbSupersedence

`func NewKbSupersedence(kbId string, supersededBy KbSupersededBy, ) *KbSupersedence`

NewKbSupersedence instantiates a new KbSupersedence object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewKbSupersedenceWithDefaults

`func NewKbSupersedenceWithDefaults() *KbSupersedence`

NewKbSupersedenceWithDefaults instantiates a new KbSupersedence object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKbId

`func (o *KbSupersedence) GetKbId() string`

GetKbId returns the KbId field if non-nil, zero value otherwise.

### GetKbIdOk

`func (o *KbSupersedence) GetKbIdOk() (*string, bool)`

GetKbIdOk returns a tuple with the KbId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKbId

`func (o *KbSupersedence) SetKbId(v string)`

SetKbId sets KbId field to given value.


### GetSupersededBy

`func (o *KbSupersedence) GetSupersededBy() KbSupersededBy`

GetSupersededBy returns the SupersededBy field if non-nil, zero value otherwise.

### GetSupersededByOk

`func (o *KbSupersedence) GetSupersededByOk() (*KbSupersededBy, bool)`

GetSupersededByOk returns a tuple with the SupersededBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupersededBy

`func (o *KbSupersedence) SetSupersededBy(v KbSupersededBy)`

SetSupersededBy sets SupersededBy field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


