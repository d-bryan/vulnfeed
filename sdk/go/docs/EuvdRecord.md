# EuvdRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aliases** | **[]string** | Other IDs of the same vulnerability, CVE IDs among them. | 
**Assigner** | Pointer to **string** |  | [optional] 
**BaseScore** | **float64** | Base score in the CVSS version given by baseScoreVersion. | 
**BaseScoreVector** | Pointer to **string** |  | [optional] 
**BaseScoreVersion** | Pointer to **string** |  | [optional] 
**DatePublished** | Pointer to **time.Time** |  | [optional] 
**DateUpdated** | Pointer to **time.Time** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**EnisaUuid** | Pointer to **string** |  | [optional] 
**Epss** | **float64** | EPSS score as EUVD states it. | 
**EuvdId** | **string** | EUVD ID, such as EUVD-2024-0001. | 
**ExploitedSince** | Pointer to **time.Time** |  | [optional] 
**References** | [**[]CveReference**](CveReference.md) |  | 

## Methods

### NewEuvdRecord

`func NewEuvdRecord(aliases []string, baseScore float64, epss float64, euvdId string, references []CveReference, ) *EuvdRecord`

NewEuvdRecord instantiates a new EuvdRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEuvdRecordWithDefaults

`func NewEuvdRecordWithDefaults() *EuvdRecord`

NewEuvdRecordWithDefaults instantiates a new EuvdRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAliases

`func (o *EuvdRecord) GetAliases() []string`

GetAliases returns the Aliases field if non-nil, zero value otherwise.

### GetAliasesOk

`func (o *EuvdRecord) GetAliasesOk() (*[]string, bool)`

GetAliasesOk returns a tuple with the Aliases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAliases

`func (o *EuvdRecord) SetAliases(v []string)`

SetAliases sets Aliases field to given value.


### SetAliasesNil

`func (o *EuvdRecord) SetAliasesNil(b bool)`

 SetAliasesNil sets the value for Aliases to be an explicit nil

### UnsetAliases
`func (o *EuvdRecord) UnsetAliases()`

UnsetAliases ensures that no value is present for Aliases, not even an explicit nil
### GetAssigner

`func (o *EuvdRecord) GetAssigner() string`

GetAssigner returns the Assigner field if non-nil, zero value otherwise.

### GetAssignerOk

`func (o *EuvdRecord) GetAssignerOk() (*string, bool)`

GetAssignerOk returns a tuple with the Assigner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssigner

`func (o *EuvdRecord) SetAssigner(v string)`

SetAssigner sets Assigner field to given value.

### HasAssigner

`func (o *EuvdRecord) HasAssigner() bool`

HasAssigner returns a boolean if a field has been set.

### GetBaseScore

`func (o *EuvdRecord) GetBaseScore() float64`

GetBaseScore returns the BaseScore field if non-nil, zero value otherwise.

### GetBaseScoreOk

`func (o *EuvdRecord) GetBaseScoreOk() (*float64, bool)`

GetBaseScoreOk returns a tuple with the BaseScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseScore

`func (o *EuvdRecord) SetBaseScore(v float64)`

SetBaseScore sets BaseScore field to given value.


### GetBaseScoreVector

`func (o *EuvdRecord) GetBaseScoreVector() string`

GetBaseScoreVector returns the BaseScoreVector field if non-nil, zero value otherwise.

### GetBaseScoreVectorOk

`func (o *EuvdRecord) GetBaseScoreVectorOk() (*string, bool)`

GetBaseScoreVectorOk returns a tuple with the BaseScoreVector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseScoreVector

`func (o *EuvdRecord) SetBaseScoreVector(v string)`

SetBaseScoreVector sets BaseScoreVector field to given value.

### HasBaseScoreVector

`func (o *EuvdRecord) HasBaseScoreVector() bool`

HasBaseScoreVector returns a boolean if a field has been set.

### GetBaseScoreVersion

`func (o *EuvdRecord) GetBaseScoreVersion() string`

GetBaseScoreVersion returns the BaseScoreVersion field if non-nil, zero value otherwise.

### GetBaseScoreVersionOk

`func (o *EuvdRecord) GetBaseScoreVersionOk() (*string, bool)`

GetBaseScoreVersionOk returns a tuple with the BaseScoreVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseScoreVersion

`func (o *EuvdRecord) SetBaseScoreVersion(v string)`

SetBaseScoreVersion sets BaseScoreVersion field to given value.

### HasBaseScoreVersion

`func (o *EuvdRecord) HasBaseScoreVersion() bool`

HasBaseScoreVersion returns a boolean if a field has been set.

### GetDatePublished

`func (o *EuvdRecord) GetDatePublished() time.Time`

GetDatePublished returns the DatePublished field if non-nil, zero value otherwise.

### GetDatePublishedOk

`func (o *EuvdRecord) GetDatePublishedOk() (*time.Time, bool)`

GetDatePublishedOk returns a tuple with the DatePublished field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatePublished

`func (o *EuvdRecord) SetDatePublished(v time.Time)`

SetDatePublished sets DatePublished field to given value.

### HasDatePublished

`func (o *EuvdRecord) HasDatePublished() bool`

HasDatePublished returns a boolean if a field has been set.

### GetDateUpdated

`func (o *EuvdRecord) GetDateUpdated() time.Time`

GetDateUpdated returns the DateUpdated field if non-nil, zero value otherwise.

### GetDateUpdatedOk

`func (o *EuvdRecord) GetDateUpdatedOk() (*time.Time, bool)`

GetDateUpdatedOk returns a tuple with the DateUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateUpdated

`func (o *EuvdRecord) SetDateUpdated(v time.Time)`

SetDateUpdated sets DateUpdated field to given value.

### HasDateUpdated

`func (o *EuvdRecord) HasDateUpdated() bool`

HasDateUpdated returns a boolean if a field has been set.

### GetDescription

`func (o *EuvdRecord) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *EuvdRecord) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *EuvdRecord) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *EuvdRecord) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnisaUuid

`func (o *EuvdRecord) GetEnisaUuid() string`

GetEnisaUuid returns the EnisaUuid field if non-nil, zero value otherwise.

### GetEnisaUuidOk

`func (o *EuvdRecord) GetEnisaUuidOk() (*string, bool)`

GetEnisaUuidOk returns a tuple with the EnisaUuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnisaUuid

`func (o *EuvdRecord) SetEnisaUuid(v string)`

SetEnisaUuid sets EnisaUuid field to given value.

### HasEnisaUuid

`func (o *EuvdRecord) HasEnisaUuid() bool`

HasEnisaUuid returns a boolean if a field has been set.

### GetEpss

`func (o *EuvdRecord) GetEpss() float64`

GetEpss returns the Epss field if non-nil, zero value otherwise.

### GetEpssOk

`func (o *EuvdRecord) GetEpssOk() (*float64, bool)`

GetEpssOk returns a tuple with the Epss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEpss

`func (o *EuvdRecord) SetEpss(v float64)`

SetEpss sets Epss field to given value.


### GetEuvdId

`func (o *EuvdRecord) GetEuvdId() string`

GetEuvdId returns the EuvdId field if non-nil, zero value otherwise.

### GetEuvdIdOk

`func (o *EuvdRecord) GetEuvdIdOk() (*string, bool)`

GetEuvdIdOk returns a tuple with the EuvdId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEuvdId

`func (o *EuvdRecord) SetEuvdId(v string)`

SetEuvdId sets EuvdId field to given value.


### GetExploitedSince

`func (o *EuvdRecord) GetExploitedSince() time.Time`

GetExploitedSince returns the ExploitedSince field if non-nil, zero value otherwise.

### GetExploitedSinceOk

`func (o *EuvdRecord) GetExploitedSinceOk() (*time.Time, bool)`

GetExploitedSinceOk returns a tuple with the ExploitedSince field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExploitedSince

`func (o *EuvdRecord) SetExploitedSince(v time.Time)`

SetExploitedSince sets ExploitedSince field to given value.

### HasExploitedSince

`func (o *EuvdRecord) HasExploitedSince() bool`

HasExploitedSince returns a boolean if a field has been set.

### GetReferences

`func (o *EuvdRecord) GetReferences() []CveReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *EuvdRecord) GetReferencesOk() (*[]CveReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *EuvdRecord) SetReferences(v []CveReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *EuvdRecord) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *EuvdRecord) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


