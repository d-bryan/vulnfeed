# PaloaltoRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdvisoryId** | **string** |  | 
**Affected** | [**[]CveCpe**](CveCpe.md) |  | 
**Configurations** | **[]string** | Configurations required to be vulnerable. | 
**CveId** | **string** |  | 
**Cvss3** | [**[]CveCvss3**](CveCvss3.md) |  | 
**Cvss40** | [**[]CveCvss40**](CveCvss40.md) |  | 
**DatePublic** | Pointer to **time.Time** |  | [optional] 
**Descriptions** | **[]string** |  | 
**Exploits** | **[]string** |  | 
**Impacts** | **[]string** | CAPEC IDs, such as CAPEC-88. | 
**ProblemTypes** | **[]string** | CWE IDs, such as CWE-77. | 
**References** | [**[]CveReference**](CveReference.md) |  | 
**Solutions** | **[]string** |  | 
**Title** | Pointer to **string** |  | [optional] 
**Workarounds** | **[]string** |  | 

## Methods

### NewPaloaltoRecord

`func NewPaloaltoRecord(advisoryId string, affected []CveCpe, configurations []string, cveId string, cvss3 []CveCvss3, cvss40 []CveCvss40, descriptions []string, exploits []string, impacts []string, problemTypes []string, references []CveReference, solutions []string, workarounds []string, ) *PaloaltoRecord`

NewPaloaltoRecord instantiates a new PaloaltoRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaloaltoRecordWithDefaults

`func NewPaloaltoRecordWithDefaults() *PaloaltoRecord`

NewPaloaltoRecordWithDefaults instantiates a new PaloaltoRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvisoryId

`func (o *PaloaltoRecord) GetAdvisoryId() string`

GetAdvisoryId returns the AdvisoryId field if non-nil, zero value otherwise.

### GetAdvisoryIdOk

`func (o *PaloaltoRecord) GetAdvisoryIdOk() (*string, bool)`

GetAdvisoryIdOk returns a tuple with the AdvisoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvisoryId

`func (o *PaloaltoRecord) SetAdvisoryId(v string)`

SetAdvisoryId sets AdvisoryId field to given value.


### GetAffected

`func (o *PaloaltoRecord) GetAffected() []CveCpe`

GetAffected returns the Affected field if non-nil, zero value otherwise.

### GetAffectedOk

`func (o *PaloaltoRecord) GetAffectedOk() (*[]CveCpe, bool)`

GetAffectedOk returns a tuple with the Affected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffected

`func (o *PaloaltoRecord) SetAffected(v []CveCpe)`

SetAffected sets Affected field to given value.


### SetAffectedNil

`func (o *PaloaltoRecord) SetAffectedNil(b bool)`

 SetAffectedNil sets the value for Affected to be an explicit nil

### UnsetAffected
`func (o *PaloaltoRecord) UnsetAffected()`

UnsetAffected ensures that no value is present for Affected, not even an explicit nil
### GetConfigurations

`func (o *PaloaltoRecord) GetConfigurations() []string`

GetConfigurations returns the Configurations field if non-nil, zero value otherwise.

### GetConfigurationsOk

`func (o *PaloaltoRecord) GetConfigurationsOk() (*[]string, bool)`

GetConfigurationsOk returns a tuple with the Configurations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigurations

`func (o *PaloaltoRecord) SetConfigurations(v []string)`

SetConfigurations sets Configurations field to given value.


### SetConfigurationsNil

`func (o *PaloaltoRecord) SetConfigurationsNil(b bool)`

 SetConfigurationsNil sets the value for Configurations to be an explicit nil

### UnsetConfigurations
`func (o *PaloaltoRecord) UnsetConfigurations()`

UnsetConfigurations ensures that no value is present for Configurations, not even an explicit nil
### GetCveId

`func (o *PaloaltoRecord) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *PaloaltoRecord) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *PaloaltoRecord) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetCvss3

`func (o *PaloaltoRecord) GetCvss3() []CveCvss3`

GetCvss3 returns the Cvss3 field if non-nil, zero value otherwise.

### GetCvss3Ok

`func (o *PaloaltoRecord) GetCvss3Ok() (*[]CveCvss3, bool)`

GetCvss3Ok returns a tuple with the Cvss3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss3

`func (o *PaloaltoRecord) SetCvss3(v []CveCvss3)`

SetCvss3 sets Cvss3 field to given value.


### SetCvss3Nil

`func (o *PaloaltoRecord) SetCvss3Nil(b bool)`

 SetCvss3Nil sets the value for Cvss3 to be an explicit nil

### UnsetCvss3
`func (o *PaloaltoRecord) UnsetCvss3()`

UnsetCvss3 ensures that no value is present for Cvss3, not even an explicit nil
### GetCvss40

`func (o *PaloaltoRecord) GetCvss40() []CveCvss40`

GetCvss40 returns the Cvss40 field if non-nil, zero value otherwise.

### GetCvss40Ok

`func (o *PaloaltoRecord) GetCvss40Ok() (*[]CveCvss40, bool)`

GetCvss40Ok returns a tuple with the Cvss40 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss40

`func (o *PaloaltoRecord) SetCvss40(v []CveCvss40)`

SetCvss40 sets Cvss40 field to given value.


### SetCvss40Nil

`func (o *PaloaltoRecord) SetCvss40Nil(b bool)`

 SetCvss40Nil sets the value for Cvss40 to be an explicit nil

### UnsetCvss40
`func (o *PaloaltoRecord) UnsetCvss40()`

UnsetCvss40 ensures that no value is present for Cvss40, not even an explicit nil
### GetDatePublic

`func (o *PaloaltoRecord) GetDatePublic() time.Time`

GetDatePublic returns the DatePublic field if non-nil, zero value otherwise.

### GetDatePublicOk

`func (o *PaloaltoRecord) GetDatePublicOk() (*time.Time, bool)`

GetDatePublicOk returns a tuple with the DatePublic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatePublic

`func (o *PaloaltoRecord) SetDatePublic(v time.Time)`

SetDatePublic sets DatePublic field to given value.

### HasDatePublic

`func (o *PaloaltoRecord) HasDatePublic() bool`

HasDatePublic returns a boolean if a field has been set.

### GetDescriptions

`func (o *PaloaltoRecord) GetDescriptions() []string`

GetDescriptions returns the Descriptions field if non-nil, zero value otherwise.

### GetDescriptionsOk

`func (o *PaloaltoRecord) GetDescriptionsOk() (*[]string, bool)`

GetDescriptionsOk returns a tuple with the Descriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescriptions

`func (o *PaloaltoRecord) SetDescriptions(v []string)`

SetDescriptions sets Descriptions field to given value.


### SetDescriptionsNil

`func (o *PaloaltoRecord) SetDescriptionsNil(b bool)`

 SetDescriptionsNil sets the value for Descriptions to be an explicit nil

### UnsetDescriptions
`func (o *PaloaltoRecord) UnsetDescriptions()`

UnsetDescriptions ensures that no value is present for Descriptions, not even an explicit nil
### GetExploits

`func (o *PaloaltoRecord) GetExploits() []string`

GetExploits returns the Exploits field if non-nil, zero value otherwise.

### GetExploitsOk

`func (o *PaloaltoRecord) GetExploitsOk() (*[]string, bool)`

GetExploitsOk returns a tuple with the Exploits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExploits

`func (o *PaloaltoRecord) SetExploits(v []string)`

SetExploits sets Exploits field to given value.


### SetExploitsNil

`func (o *PaloaltoRecord) SetExploitsNil(b bool)`

 SetExploitsNil sets the value for Exploits to be an explicit nil

### UnsetExploits
`func (o *PaloaltoRecord) UnsetExploits()`

UnsetExploits ensures that no value is present for Exploits, not even an explicit nil
### GetImpacts

`func (o *PaloaltoRecord) GetImpacts() []string`

GetImpacts returns the Impacts field if non-nil, zero value otherwise.

### GetImpactsOk

`func (o *PaloaltoRecord) GetImpactsOk() (*[]string, bool)`

GetImpactsOk returns a tuple with the Impacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpacts

`func (o *PaloaltoRecord) SetImpacts(v []string)`

SetImpacts sets Impacts field to given value.


### SetImpactsNil

`func (o *PaloaltoRecord) SetImpactsNil(b bool)`

 SetImpactsNil sets the value for Impacts to be an explicit nil

### UnsetImpacts
`func (o *PaloaltoRecord) UnsetImpacts()`

UnsetImpacts ensures that no value is present for Impacts, not even an explicit nil
### GetProblemTypes

`func (o *PaloaltoRecord) GetProblemTypes() []string`

GetProblemTypes returns the ProblemTypes field if non-nil, zero value otherwise.

### GetProblemTypesOk

`func (o *PaloaltoRecord) GetProblemTypesOk() (*[]string, bool)`

GetProblemTypesOk returns a tuple with the ProblemTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProblemTypes

`func (o *PaloaltoRecord) SetProblemTypes(v []string)`

SetProblemTypes sets ProblemTypes field to given value.


### SetProblemTypesNil

`func (o *PaloaltoRecord) SetProblemTypesNil(b bool)`

 SetProblemTypesNil sets the value for ProblemTypes to be an explicit nil

### UnsetProblemTypes
`func (o *PaloaltoRecord) UnsetProblemTypes()`

UnsetProblemTypes ensures that no value is present for ProblemTypes, not even an explicit nil
### GetReferences

`func (o *PaloaltoRecord) GetReferences() []CveReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *PaloaltoRecord) GetReferencesOk() (*[]CveReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *PaloaltoRecord) SetReferences(v []CveReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *PaloaltoRecord) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *PaloaltoRecord) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil
### GetSolutions

`func (o *PaloaltoRecord) GetSolutions() []string`

GetSolutions returns the Solutions field if non-nil, zero value otherwise.

### GetSolutionsOk

`func (o *PaloaltoRecord) GetSolutionsOk() (*[]string, bool)`

GetSolutionsOk returns a tuple with the Solutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSolutions

`func (o *PaloaltoRecord) SetSolutions(v []string)`

SetSolutions sets Solutions field to given value.


### SetSolutionsNil

`func (o *PaloaltoRecord) SetSolutionsNil(b bool)`

 SetSolutionsNil sets the value for Solutions to be an explicit nil

### UnsetSolutions
`func (o *PaloaltoRecord) UnsetSolutions()`

UnsetSolutions ensures that no value is present for Solutions, not even an explicit nil
### GetTitle

`func (o *PaloaltoRecord) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PaloaltoRecord) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PaloaltoRecord) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *PaloaltoRecord) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetWorkarounds

`func (o *PaloaltoRecord) GetWorkarounds() []string`

GetWorkarounds returns the Workarounds field if non-nil, zero value otherwise.

### GetWorkaroundsOk

`func (o *PaloaltoRecord) GetWorkaroundsOk() (*[]string, bool)`

GetWorkaroundsOk returns a tuple with the Workarounds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkarounds

`func (o *PaloaltoRecord) SetWorkarounds(v []string)`

SetWorkarounds sets Workarounds field to given value.


### SetWorkaroundsNil

`func (o *PaloaltoRecord) SetWorkaroundsNil(b bool)`

 SetWorkaroundsNil sets the value for Workarounds to be an explicit nil

### UnsetWorkarounds
`func (o *PaloaltoRecord) UnsetWorkarounds()`

UnsetWorkarounds ensures that no value is present for Workarounds, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


