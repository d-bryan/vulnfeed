# MsrcRevision

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **string** | The revision date as published, with or without a trailing Z. | [optional] 
**Description** | Pointer to **string** | What changed. May hold HTML; do not render it unsanitized. | [optional] 
**Number** | Pointer to **string** | The revision number, such as 1.0. | [optional] 

## Methods

### NewMsrcRevision

`func NewMsrcRevision() *MsrcRevision`

NewMsrcRevision instantiates a new MsrcRevision object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMsrcRevisionWithDefaults

`func NewMsrcRevisionWithDefaults() *MsrcRevision`

NewMsrcRevisionWithDefaults instantiates a new MsrcRevision object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *MsrcRevision) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *MsrcRevision) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *MsrcRevision) SetDate(v string)`

SetDate sets Date field to given value.

### HasDate

`func (o *MsrcRevision) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetDescription

`func (o *MsrcRevision) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MsrcRevision) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MsrcRevision) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *MsrcRevision) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetNumber

`func (o *MsrcRevision) GetNumber() string`

GetNumber returns the Number field if non-nil, zero value otherwise.

### GetNumberOk

`func (o *MsrcRevision) GetNumberOk() (*string, bool)`

GetNumberOk returns a tuple with the Number field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumber

`func (o *MsrcRevision) SetNumber(v string)`

SetNumber sets Number field to given value.

### HasNumber

`func (o *MsrcRevision) HasNumber() bool`

HasNumber returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


