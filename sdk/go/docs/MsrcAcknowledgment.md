# MsrcAcknowledgment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Who is credited, as published. May hold HTML; do not render it unsanitized. | [optional] 
**Url** | Pointer to **string** | A link for the credit. | [optional] 

## Methods

### NewMsrcAcknowledgment

`func NewMsrcAcknowledgment() *MsrcAcknowledgment`

NewMsrcAcknowledgment instantiates a new MsrcAcknowledgment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMsrcAcknowledgmentWithDefaults

`func NewMsrcAcknowledgmentWithDefaults() *MsrcAcknowledgment`

NewMsrcAcknowledgmentWithDefaults instantiates a new MsrcAcknowledgment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *MsrcAcknowledgment) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MsrcAcknowledgment) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MsrcAcknowledgment) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *MsrcAcknowledgment) HasName() bool`

HasName returns a boolean if a field has been set.

### GetUrl

`func (o *MsrcAcknowledgment) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *MsrcAcknowledgment) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *MsrcAcknowledgment) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *MsrcAcknowledgment) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


