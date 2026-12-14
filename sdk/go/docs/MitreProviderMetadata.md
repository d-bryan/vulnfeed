# MitreProviderMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DateUpdated** | Pointer to **time.Time** |  | [optional] 
**OrgId** | Pointer to **string** |  | [optional] 
**ShortName** | Pointer to **string** | Such as CISA-ADP. | [optional] 

## Methods

### NewMitreProviderMetadata

`func NewMitreProviderMetadata() *MitreProviderMetadata`

NewMitreProviderMetadata instantiates a new MitreProviderMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMitreProviderMetadataWithDefaults

`func NewMitreProviderMetadataWithDefaults() *MitreProviderMetadata`

NewMitreProviderMetadataWithDefaults instantiates a new MitreProviderMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDateUpdated

`func (o *MitreProviderMetadata) GetDateUpdated() time.Time`

GetDateUpdated returns the DateUpdated field if non-nil, zero value otherwise.

### GetDateUpdatedOk

`func (o *MitreProviderMetadata) GetDateUpdatedOk() (*time.Time, bool)`

GetDateUpdatedOk returns a tuple with the DateUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateUpdated

`func (o *MitreProviderMetadata) SetDateUpdated(v time.Time)`

SetDateUpdated sets DateUpdated field to given value.

### HasDateUpdated

`func (o *MitreProviderMetadata) HasDateUpdated() bool`

HasDateUpdated returns a boolean if a field has been set.

### GetOrgId

`func (o *MitreProviderMetadata) GetOrgId() string`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *MitreProviderMetadata) GetOrgIdOk() (*string, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *MitreProviderMetadata) SetOrgId(v string)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *MitreProviderMetadata) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetShortName

`func (o *MitreProviderMetadata) GetShortName() string`

GetShortName returns the ShortName field if non-nil, zero value otherwise.

### GetShortNameOk

`func (o *MitreProviderMetadata) GetShortNameOk() (*string, bool)`

GetShortNameOk returns a tuple with the ShortName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShortName

`func (o *MitreProviderMetadata) SetShortName(v string)`

SetShortName sets ShortName field to given value.

### HasShortName

`func (o *MitreProviderMetadata) HasShortName() bool`

HasShortName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


