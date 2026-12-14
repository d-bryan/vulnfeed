# MitreProduct

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cpes** | **[]string** | CPE 2.3 strings the record lists. | 
**DefaultStatus** | Pointer to **string** | Status of versions not listed: affected, unaffected or unknown. | [optional] 
**Product** | Pointer to **string** |  | [optional] 
**Vendor** | Pointer to **string** |  | [optional] 
**Versions** | [**[]MitreProductVersion**](MitreProductVersion.md) |  | 

## Methods

### NewMitreProduct

`func NewMitreProduct(cpes []string, versions []MitreProductVersion, ) *MitreProduct`

NewMitreProduct instantiates a new MitreProduct object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMitreProductWithDefaults

`func NewMitreProductWithDefaults() *MitreProduct`

NewMitreProductWithDefaults instantiates a new MitreProduct object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCpes

`func (o *MitreProduct) GetCpes() []string`

GetCpes returns the Cpes field if non-nil, zero value otherwise.

### GetCpesOk

`func (o *MitreProduct) GetCpesOk() (*[]string, bool)`

GetCpesOk returns a tuple with the Cpes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpes

`func (o *MitreProduct) SetCpes(v []string)`

SetCpes sets Cpes field to given value.


### SetCpesNil

`func (o *MitreProduct) SetCpesNil(b bool)`

 SetCpesNil sets the value for Cpes to be an explicit nil

### UnsetCpes
`func (o *MitreProduct) UnsetCpes()`

UnsetCpes ensures that no value is present for Cpes, not even an explicit nil
### GetDefaultStatus

`func (o *MitreProduct) GetDefaultStatus() string`

GetDefaultStatus returns the DefaultStatus field if non-nil, zero value otherwise.

### GetDefaultStatusOk

`func (o *MitreProduct) GetDefaultStatusOk() (*string, bool)`

GetDefaultStatusOk returns a tuple with the DefaultStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultStatus

`func (o *MitreProduct) SetDefaultStatus(v string)`

SetDefaultStatus sets DefaultStatus field to given value.

### HasDefaultStatus

`func (o *MitreProduct) HasDefaultStatus() bool`

HasDefaultStatus returns a boolean if a field has been set.

### GetProduct

`func (o *MitreProduct) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *MitreProduct) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *MitreProduct) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *MitreProduct) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetVendor

`func (o *MitreProduct) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *MitreProduct) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *MitreProduct) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *MitreProduct) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### GetVersions

`func (o *MitreProduct) GetVersions() []MitreProductVersion`

GetVersions returns the Versions field if non-nil, zero value otherwise.

### GetVersionsOk

`func (o *MitreProduct) GetVersionsOk() (*[]MitreProductVersion, bool)`

GetVersionsOk returns a tuple with the Versions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersions

`func (o *MitreProduct) SetVersions(v []MitreProductVersion)`

SetVersions sets Versions field to given value.


### SetVersionsNil

`func (o *MitreProduct) SetVersionsNil(b bool)`

 SetVersionsNil sets the value for Versions to be an explicit nil

### UnsetVersions
`func (o *MitreProduct) UnsetVersions()`

UnsetVersions ensures that no value is present for Versions, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


