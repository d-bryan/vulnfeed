# MitreSsvc

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Automatable** | Pointer to **string** | yes or no. | [optional] 
**Exploitation** | Pointer to **string** | none, poc or active. | [optional] 
**Role** | Pointer to **string** |  | [optional] 
**TechnicalImpact** | Pointer to **string** | partial or total. | [optional] 
**Timestamp** | Pointer to **time.Time** |  | [optional] 
**Version** | Pointer to **string** |  | [optional] 

## Methods

### NewMitreSsvc

`func NewMitreSsvc() *MitreSsvc`

NewMitreSsvc instantiates a new MitreSsvc object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMitreSsvcWithDefaults

`func NewMitreSsvcWithDefaults() *MitreSsvc`

NewMitreSsvcWithDefaults instantiates a new MitreSsvc object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutomatable

`func (o *MitreSsvc) GetAutomatable() string`

GetAutomatable returns the Automatable field if non-nil, zero value otherwise.

### GetAutomatableOk

`func (o *MitreSsvc) GetAutomatableOk() (*string, bool)`

GetAutomatableOk returns a tuple with the Automatable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutomatable

`func (o *MitreSsvc) SetAutomatable(v string)`

SetAutomatable sets Automatable field to given value.

### HasAutomatable

`func (o *MitreSsvc) HasAutomatable() bool`

HasAutomatable returns a boolean if a field has been set.

### GetExploitation

`func (o *MitreSsvc) GetExploitation() string`

GetExploitation returns the Exploitation field if non-nil, zero value otherwise.

### GetExploitationOk

`func (o *MitreSsvc) GetExploitationOk() (*string, bool)`

GetExploitationOk returns a tuple with the Exploitation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExploitation

`func (o *MitreSsvc) SetExploitation(v string)`

SetExploitation sets Exploitation field to given value.

### HasExploitation

`func (o *MitreSsvc) HasExploitation() bool`

HasExploitation returns a boolean if a field has been set.

### GetRole

`func (o *MitreSsvc) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *MitreSsvc) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *MitreSsvc) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *MitreSsvc) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetTechnicalImpact

`func (o *MitreSsvc) GetTechnicalImpact() string`

GetTechnicalImpact returns the TechnicalImpact field if non-nil, zero value otherwise.

### GetTechnicalImpactOk

`func (o *MitreSsvc) GetTechnicalImpactOk() (*string, bool)`

GetTechnicalImpactOk returns a tuple with the TechnicalImpact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTechnicalImpact

`func (o *MitreSsvc) SetTechnicalImpact(v string)`

SetTechnicalImpact sets TechnicalImpact field to given value.

### HasTechnicalImpact

`func (o *MitreSsvc) HasTechnicalImpact() bool`

HasTechnicalImpact returns a boolean if a field has been set.

### GetTimestamp

`func (o *MitreSsvc) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *MitreSsvc) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *MitreSsvc) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *MitreSsvc) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetVersion

`func (o *MitreSsvc) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *MitreSsvc) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *MitreSsvc) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *MitreSsvc) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


