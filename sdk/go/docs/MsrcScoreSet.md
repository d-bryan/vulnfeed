# MsrcScoreSet

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BaseScore** | Pointer to **string** | CVSS base score as published, such as \&quot;9.8\&quot;. | [optional] 
**TemporalScore** | Pointer to **string** | CVSS temporal score as published. | [optional] 
**Vector** | Pointer to **string** | CVSS vector string. | [optional] 

## Methods

### NewMsrcScoreSet

`func NewMsrcScoreSet() *MsrcScoreSet`

NewMsrcScoreSet instantiates a new MsrcScoreSet object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMsrcScoreSetWithDefaults

`func NewMsrcScoreSetWithDefaults() *MsrcScoreSet`

NewMsrcScoreSetWithDefaults instantiates a new MsrcScoreSet object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBaseScore

`func (o *MsrcScoreSet) GetBaseScore() string`

GetBaseScore returns the BaseScore field if non-nil, zero value otherwise.

### GetBaseScoreOk

`func (o *MsrcScoreSet) GetBaseScoreOk() (*string, bool)`

GetBaseScoreOk returns a tuple with the BaseScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseScore

`func (o *MsrcScoreSet) SetBaseScore(v string)`

SetBaseScore sets BaseScore field to given value.

### HasBaseScore

`func (o *MsrcScoreSet) HasBaseScore() bool`

HasBaseScore returns a boolean if a field has been set.

### GetTemporalScore

`func (o *MsrcScoreSet) GetTemporalScore() string`

GetTemporalScore returns the TemporalScore field if non-nil, zero value otherwise.

### GetTemporalScoreOk

`func (o *MsrcScoreSet) GetTemporalScoreOk() (*string, bool)`

GetTemporalScoreOk returns a tuple with the TemporalScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemporalScore

`func (o *MsrcScoreSet) SetTemporalScore(v string)`

SetTemporalScore sets TemporalScore field to given value.

### HasTemporalScore

`func (o *MsrcScoreSet) HasTemporalScore() bool`

HasTemporalScore returns a boolean if a field has been set.

### GetVector

`func (o *MsrcScoreSet) GetVector() string`

GetVector returns the Vector field if non-nil, zero value otherwise.

### GetVectorOk

`func (o *MsrcScoreSet) GetVectorOk() (*string, bool)`

GetVectorOk returns a tuple with the Vector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVector

`func (o *MsrcScoreSet) SetVector(v string)`

SetVector sets Vector field to given value.

### HasVector

`func (o *MsrcScoreSet) HasVector() bool`

HasVector returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


