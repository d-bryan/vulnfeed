# OvalDefinition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Advisory** | [**OvalAdvisory**](OvalAdvisory.md) |  | 
**AffectedPackages** | [**[]OvalPackage**](OvalPackage.md) | The packages the definition affects. Version comparison is left to the client (OOS-001). | 
**Debian** | Pointer to [**OvalDebian**](OvalDebian.md) |  | [optional] 
**DefinitionId** | **string** | The definition&#39;s ID in its feed, such as oval:org.debian:def:1234 or ALAS2023-2026-1710. | 
**Description** | Pointer to **string** | The definition&#39;s description as published. | [optional] 
**References** | [**[]OvalReference**](OvalReference.md) | The definition&#39;s references. | 
**Title** | Pointer to **string** | The definition&#39;s title. | [optional] 

## Methods

### NewOvalDefinition

`func NewOvalDefinition(advisory OvalAdvisory, affectedPackages []OvalPackage, definitionId string, references []OvalReference, ) *OvalDefinition`

NewOvalDefinition instantiates a new OvalDefinition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalDefinitionWithDefaults

`func NewOvalDefinitionWithDefaults() *OvalDefinition`

NewOvalDefinitionWithDefaults instantiates a new OvalDefinition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvisory

`func (o *OvalDefinition) GetAdvisory() OvalAdvisory`

GetAdvisory returns the Advisory field if non-nil, zero value otherwise.

### GetAdvisoryOk

`func (o *OvalDefinition) GetAdvisoryOk() (*OvalAdvisory, bool)`

GetAdvisoryOk returns a tuple with the Advisory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvisory

`func (o *OvalDefinition) SetAdvisory(v OvalAdvisory)`

SetAdvisory sets Advisory field to given value.


### GetAffectedPackages

`func (o *OvalDefinition) GetAffectedPackages() []OvalPackage`

GetAffectedPackages returns the AffectedPackages field if non-nil, zero value otherwise.

### GetAffectedPackagesOk

`func (o *OvalDefinition) GetAffectedPackagesOk() (*[]OvalPackage, bool)`

GetAffectedPackagesOk returns a tuple with the AffectedPackages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedPackages

`func (o *OvalDefinition) SetAffectedPackages(v []OvalPackage)`

SetAffectedPackages sets AffectedPackages field to given value.


### SetAffectedPackagesNil

`func (o *OvalDefinition) SetAffectedPackagesNil(b bool)`

 SetAffectedPackagesNil sets the value for AffectedPackages to be an explicit nil

### UnsetAffectedPackages
`func (o *OvalDefinition) UnsetAffectedPackages()`

UnsetAffectedPackages ensures that no value is present for AffectedPackages, not even an explicit nil
### GetDebian

`func (o *OvalDefinition) GetDebian() OvalDebian`

GetDebian returns the Debian field if non-nil, zero value otherwise.

### GetDebianOk

`func (o *OvalDefinition) GetDebianOk() (*OvalDebian, bool)`

GetDebianOk returns a tuple with the Debian field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDebian

`func (o *OvalDefinition) SetDebian(v OvalDebian)`

SetDebian sets Debian field to given value.

### HasDebian

`func (o *OvalDefinition) HasDebian() bool`

HasDebian returns a boolean if a field has been set.

### GetDefinitionId

`func (o *OvalDefinition) GetDefinitionId() string`

GetDefinitionId returns the DefinitionId field if non-nil, zero value otherwise.

### GetDefinitionIdOk

`func (o *OvalDefinition) GetDefinitionIdOk() (*string, bool)`

GetDefinitionIdOk returns a tuple with the DefinitionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinitionId

`func (o *OvalDefinition) SetDefinitionId(v string)`

SetDefinitionId sets DefinitionId field to given value.


### GetDescription

`func (o *OvalDefinition) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OvalDefinition) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OvalDefinition) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OvalDefinition) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetReferences

`func (o *OvalDefinition) GetReferences() []OvalReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *OvalDefinition) GetReferencesOk() (*[]OvalReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *OvalDefinition) SetReferences(v []OvalReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *OvalDefinition) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *OvalDefinition) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil
### GetTitle

`func (o *OvalDefinition) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *OvalDefinition) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *OvalDefinition) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *OvalDefinition) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


