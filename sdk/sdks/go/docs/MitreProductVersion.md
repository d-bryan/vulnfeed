# MitreProductVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LessThan** | Pointer to **string** |  | [optional] 
**LessThanOrEqual** | Pointer to **string** |  | [optional] 
**Status** | **string** | affected, unaffected or unknown. | 
**Version** | **string** |  | 
**VersionType** | Pointer to **string** |  | [optional] 

## Methods

### NewMitreProductVersion

`func NewMitreProductVersion(status string, version string, ) *MitreProductVersion`

NewMitreProductVersion instantiates a new MitreProductVersion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMitreProductVersionWithDefaults

`func NewMitreProductVersionWithDefaults() *MitreProductVersion`

NewMitreProductVersionWithDefaults instantiates a new MitreProductVersion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLessThan

`func (o *MitreProductVersion) GetLessThan() string`

GetLessThan returns the LessThan field if non-nil, zero value otherwise.

### GetLessThanOk

`func (o *MitreProductVersion) GetLessThanOk() (*string, bool)`

GetLessThanOk returns a tuple with the LessThan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLessThan

`func (o *MitreProductVersion) SetLessThan(v string)`

SetLessThan sets LessThan field to given value.

### HasLessThan

`func (o *MitreProductVersion) HasLessThan() bool`

HasLessThan returns a boolean if a field has been set.

### GetLessThanOrEqual

`func (o *MitreProductVersion) GetLessThanOrEqual() string`

GetLessThanOrEqual returns the LessThanOrEqual field if non-nil, zero value otherwise.

### GetLessThanOrEqualOk

`func (o *MitreProductVersion) GetLessThanOrEqualOk() (*string, bool)`

GetLessThanOrEqualOk returns a tuple with the LessThanOrEqual field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLessThanOrEqual

`func (o *MitreProductVersion) SetLessThanOrEqual(v string)`

SetLessThanOrEqual sets LessThanOrEqual field to given value.

### HasLessThanOrEqual

`func (o *MitreProductVersion) HasLessThanOrEqual() bool`

HasLessThanOrEqual returns a boolean if a field has been set.

### GetStatus

`func (o *MitreProductVersion) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MitreProductVersion) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MitreProductVersion) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetVersion

`func (o *MitreProductVersion) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *MitreProductVersion) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *MitreProductVersion) SetVersion(v string)`

SetVersion sets Version field to given value.


### GetVersionType

`func (o *MitreProductVersion) GetVersionType() string`

GetVersionType returns the VersionType field if non-nil, zero value otherwise.

### GetVersionTypeOk

`func (o *MitreProductVersion) GetVersionTypeOk() (*string, bool)`

GetVersionTypeOk returns a tuple with the VersionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionType

`func (o *MitreProductVersion) SetVersionType(v string)`

SetVersionType sets VersionType field to given value.

### HasVersionType

`func (o *MitreProductVersion) HasVersionType() bool`

HasVersionType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


