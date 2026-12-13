# MitreContainer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Affected** | [**[]MitreProduct**](MitreProduct.md) |  | 
**ContainerType** | **string** | CNA or ADP. | 
**DatePublic** | Pointer to **time.Time** |  | [optional] 
**Descriptions** | [**[]CveDescription**](CveDescription.md) |  | 
**Metrics** | [**[]MitreMetric**](MitreMetric.md) |  | 
**ProblemTypes** | [**[]MitreProblemType**](MitreProblemType.md) |  | 
**ProviderMetadata** | [**MitreProviderMetadata**](MitreProviderMetadata.md) |  | 
**References** | [**[]CveReference**](CveReference.md) |  | 
**Title** | Pointer to **string** |  | [optional] 

## Methods

### NewMitreContainer

`func NewMitreContainer(affected []MitreProduct, containerType string, descriptions []CveDescription, metrics []MitreMetric, problemTypes []MitreProblemType, providerMetadata MitreProviderMetadata, references []CveReference, ) *MitreContainer`

NewMitreContainer instantiates a new MitreContainer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMitreContainerWithDefaults

`func NewMitreContainerWithDefaults() *MitreContainer`

NewMitreContainerWithDefaults instantiates a new MitreContainer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAffected

`func (o *MitreContainer) GetAffected() []MitreProduct`

GetAffected returns the Affected field if non-nil, zero value otherwise.

### GetAffectedOk

`func (o *MitreContainer) GetAffectedOk() (*[]MitreProduct, bool)`

GetAffectedOk returns a tuple with the Affected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffected

`func (o *MitreContainer) SetAffected(v []MitreProduct)`

SetAffected sets Affected field to given value.


### SetAffectedNil

`func (o *MitreContainer) SetAffectedNil(b bool)`

 SetAffectedNil sets the value for Affected to be an explicit nil

### UnsetAffected
`func (o *MitreContainer) UnsetAffected()`

UnsetAffected ensures that no value is present for Affected, not even an explicit nil
### GetContainerType

`func (o *MitreContainer) GetContainerType() string`

GetContainerType returns the ContainerType field if non-nil, zero value otherwise.

### GetContainerTypeOk

`func (o *MitreContainer) GetContainerTypeOk() (*string, bool)`

GetContainerTypeOk returns a tuple with the ContainerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerType

`func (o *MitreContainer) SetContainerType(v string)`

SetContainerType sets ContainerType field to given value.


### GetDatePublic

`func (o *MitreContainer) GetDatePublic() time.Time`

GetDatePublic returns the DatePublic field if non-nil, zero value otherwise.

### GetDatePublicOk

`func (o *MitreContainer) GetDatePublicOk() (*time.Time, bool)`

GetDatePublicOk returns a tuple with the DatePublic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatePublic

`func (o *MitreContainer) SetDatePublic(v time.Time)`

SetDatePublic sets DatePublic field to given value.

### HasDatePublic

`func (o *MitreContainer) HasDatePublic() bool`

HasDatePublic returns a boolean if a field has been set.

### GetDescriptions

`func (o *MitreContainer) GetDescriptions() []CveDescription`

GetDescriptions returns the Descriptions field if non-nil, zero value otherwise.

### GetDescriptionsOk

`func (o *MitreContainer) GetDescriptionsOk() (*[]CveDescription, bool)`

GetDescriptionsOk returns a tuple with the Descriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescriptions

`func (o *MitreContainer) SetDescriptions(v []CveDescription)`

SetDescriptions sets Descriptions field to given value.


### SetDescriptionsNil

`func (o *MitreContainer) SetDescriptionsNil(b bool)`

 SetDescriptionsNil sets the value for Descriptions to be an explicit nil

### UnsetDescriptions
`func (o *MitreContainer) UnsetDescriptions()`

UnsetDescriptions ensures that no value is present for Descriptions, not even an explicit nil
### GetMetrics

`func (o *MitreContainer) GetMetrics() []MitreMetric`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *MitreContainer) GetMetricsOk() (*[]MitreMetric, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *MitreContainer) SetMetrics(v []MitreMetric)`

SetMetrics sets Metrics field to given value.


### SetMetricsNil

`func (o *MitreContainer) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *MitreContainer) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetProblemTypes

`func (o *MitreContainer) GetProblemTypes() []MitreProblemType`

GetProblemTypes returns the ProblemTypes field if non-nil, zero value otherwise.

### GetProblemTypesOk

`func (o *MitreContainer) GetProblemTypesOk() (*[]MitreProblemType, bool)`

GetProblemTypesOk returns a tuple with the ProblemTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProblemTypes

`func (o *MitreContainer) SetProblemTypes(v []MitreProblemType)`

SetProblemTypes sets ProblemTypes field to given value.


### SetProblemTypesNil

`func (o *MitreContainer) SetProblemTypesNil(b bool)`

 SetProblemTypesNil sets the value for ProblemTypes to be an explicit nil

### UnsetProblemTypes
`func (o *MitreContainer) UnsetProblemTypes()`

UnsetProblemTypes ensures that no value is present for ProblemTypes, not even an explicit nil
### GetProviderMetadata

`func (o *MitreContainer) GetProviderMetadata() MitreProviderMetadata`

GetProviderMetadata returns the ProviderMetadata field if non-nil, zero value otherwise.

### GetProviderMetadataOk

`func (o *MitreContainer) GetProviderMetadataOk() (*MitreProviderMetadata, bool)`

GetProviderMetadataOk returns a tuple with the ProviderMetadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderMetadata

`func (o *MitreContainer) SetProviderMetadata(v MitreProviderMetadata)`

SetProviderMetadata sets ProviderMetadata field to given value.


### GetReferences

`func (o *MitreContainer) GetReferences() []CveReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *MitreContainer) GetReferencesOk() (*[]CveReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *MitreContainer) SetReferences(v []CveReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *MitreContainer) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *MitreContainer) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil
### GetTitle

`func (o *MitreContainer) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MitreContainer) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MitreContainer) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MitreContainer) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


