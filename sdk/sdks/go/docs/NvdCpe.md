# NvdCpe

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Edition** | Pointer to **string** |  | [optional] 
**EnvCpes** | [**[]CveCpe**](CveCpe.md) | Environmental (not vulnerable) CPEs of the same configuration. | 
**FormattedString** | Pointer to **string** | CPE 2.3 formatted string (cpe:2.3:...). | [optional] 
**Language** | Pointer to **string** |  | [optional] 
**Other** | Pointer to **string** |  | [optional] 
**Part** | Pointer to **string** |  | [optional] 
**Product** | Pointer to **string** |  | [optional] 
**SoftwareEdition** | Pointer to **string** |  | [optional] 
**TargetHw** | Pointer to **string** |  | [optional] 
**TargetSw** | Pointer to **string** |  | [optional] 
**Update** | Pointer to **string** |  | [optional] 
**Uri** | Pointer to **string** | CPE 2.2 URI binding (cpe:/...). | [optional] 
**Vendor** | Pointer to **string** |  | [optional] 
**Version** | Pointer to **string** |  | [optional] 
**VersionEndExcluding** | Pointer to **string** |  | [optional] 
**VersionEndIncluding** | Pointer to **string** |  | [optional] 
**VersionStartExcluding** | Pointer to **string** |  | [optional] 
**VersionStartIncluding** | Pointer to **string** |  | [optional] 
**WellFormedName** | Pointer to **string** | CPE well-formed name. | [optional] 

## Methods

### NewNvdCpe

`func NewNvdCpe(envCpes []CveCpe, ) *NvdCpe`

NewNvdCpe instantiates a new NvdCpe object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNvdCpeWithDefaults

`func NewNvdCpeWithDefaults() *NvdCpe`

NewNvdCpeWithDefaults instantiates a new NvdCpe object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEdition

`func (o *NvdCpe) GetEdition() string`

GetEdition returns the Edition field if non-nil, zero value otherwise.

### GetEditionOk

`func (o *NvdCpe) GetEditionOk() (*string, bool)`

GetEditionOk returns a tuple with the Edition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEdition

`func (o *NvdCpe) SetEdition(v string)`

SetEdition sets Edition field to given value.

### HasEdition

`func (o *NvdCpe) HasEdition() bool`

HasEdition returns a boolean if a field has been set.

### GetEnvCpes

`func (o *NvdCpe) GetEnvCpes() []CveCpe`

GetEnvCpes returns the EnvCpes field if non-nil, zero value otherwise.

### GetEnvCpesOk

`func (o *NvdCpe) GetEnvCpesOk() (*[]CveCpe, bool)`

GetEnvCpesOk returns a tuple with the EnvCpes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvCpes

`func (o *NvdCpe) SetEnvCpes(v []CveCpe)`

SetEnvCpes sets EnvCpes field to given value.


### SetEnvCpesNil

`func (o *NvdCpe) SetEnvCpesNil(b bool)`

 SetEnvCpesNil sets the value for EnvCpes to be an explicit nil

### UnsetEnvCpes
`func (o *NvdCpe) UnsetEnvCpes()`

UnsetEnvCpes ensures that no value is present for EnvCpes, not even an explicit nil
### GetFormattedString

`func (o *NvdCpe) GetFormattedString() string`

GetFormattedString returns the FormattedString field if non-nil, zero value otherwise.

### GetFormattedStringOk

`func (o *NvdCpe) GetFormattedStringOk() (*string, bool)`

GetFormattedStringOk returns a tuple with the FormattedString field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormattedString

`func (o *NvdCpe) SetFormattedString(v string)`

SetFormattedString sets FormattedString field to given value.

### HasFormattedString

`func (o *NvdCpe) HasFormattedString() bool`

HasFormattedString returns a boolean if a field has been set.

### GetLanguage

`func (o *NvdCpe) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *NvdCpe) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *NvdCpe) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *NvdCpe) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetOther

`func (o *NvdCpe) GetOther() string`

GetOther returns the Other field if non-nil, zero value otherwise.

### GetOtherOk

`func (o *NvdCpe) GetOtherOk() (*string, bool)`

GetOtherOk returns a tuple with the Other field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOther

`func (o *NvdCpe) SetOther(v string)`

SetOther sets Other field to given value.

### HasOther

`func (o *NvdCpe) HasOther() bool`

HasOther returns a boolean if a field has been set.

### GetPart

`func (o *NvdCpe) GetPart() string`

GetPart returns the Part field if non-nil, zero value otherwise.

### GetPartOk

`func (o *NvdCpe) GetPartOk() (*string, bool)`

GetPartOk returns a tuple with the Part field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPart

`func (o *NvdCpe) SetPart(v string)`

SetPart sets Part field to given value.

### HasPart

`func (o *NvdCpe) HasPart() bool`

HasPart returns a boolean if a field has been set.

### GetProduct

`func (o *NvdCpe) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *NvdCpe) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *NvdCpe) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *NvdCpe) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetSoftwareEdition

`func (o *NvdCpe) GetSoftwareEdition() string`

GetSoftwareEdition returns the SoftwareEdition field if non-nil, zero value otherwise.

### GetSoftwareEditionOk

`func (o *NvdCpe) GetSoftwareEditionOk() (*string, bool)`

GetSoftwareEditionOk returns a tuple with the SoftwareEdition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareEdition

`func (o *NvdCpe) SetSoftwareEdition(v string)`

SetSoftwareEdition sets SoftwareEdition field to given value.

### HasSoftwareEdition

`func (o *NvdCpe) HasSoftwareEdition() bool`

HasSoftwareEdition returns a boolean if a field has been set.

### GetTargetHw

`func (o *NvdCpe) GetTargetHw() string`

GetTargetHw returns the TargetHw field if non-nil, zero value otherwise.

### GetTargetHwOk

`func (o *NvdCpe) GetTargetHwOk() (*string, bool)`

GetTargetHwOk returns a tuple with the TargetHw field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetHw

`func (o *NvdCpe) SetTargetHw(v string)`

SetTargetHw sets TargetHw field to given value.

### HasTargetHw

`func (o *NvdCpe) HasTargetHw() bool`

HasTargetHw returns a boolean if a field has been set.

### GetTargetSw

`func (o *NvdCpe) GetTargetSw() string`

GetTargetSw returns the TargetSw field if non-nil, zero value otherwise.

### GetTargetSwOk

`func (o *NvdCpe) GetTargetSwOk() (*string, bool)`

GetTargetSwOk returns a tuple with the TargetSw field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetSw

`func (o *NvdCpe) SetTargetSw(v string)`

SetTargetSw sets TargetSw field to given value.

### HasTargetSw

`func (o *NvdCpe) HasTargetSw() bool`

HasTargetSw returns a boolean if a field has been set.

### GetUpdate

`func (o *NvdCpe) GetUpdate() string`

GetUpdate returns the Update field if non-nil, zero value otherwise.

### GetUpdateOk

`func (o *NvdCpe) GetUpdateOk() (*string, bool)`

GetUpdateOk returns a tuple with the Update field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdate

`func (o *NvdCpe) SetUpdate(v string)`

SetUpdate sets Update field to given value.

### HasUpdate

`func (o *NvdCpe) HasUpdate() bool`

HasUpdate returns a boolean if a field has been set.

### GetUri

`func (o *NvdCpe) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *NvdCpe) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *NvdCpe) SetUri(v string)`

SetUri sets Uri field to given value.

### HasUri

`func (o *NvdCpe) HasUri() bool`

HasUri returns a boolean if a field has been set.

### GetVendor

`func (o *NvdCpe) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *NvdCpe) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *NvdCpe) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *NvdCpe) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### GetVersion

`func (o *NvdCpe) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *NvdCpe) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *NvdCpe) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *NvdCpe) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVersionEndExcluding

`func (o *NvdCpe) GetVersionEndExcluding() string`

GetVersionEndExcluding returns the VersionEndExcluding field if non-nil, zero value otherwise.

### GetVersionEndExcludingOk

`func (o *NvdCpe) GetVersionEndExcludingOk() (*string, bool)`

GetVersionEndExcludingOk returns a tuple with the VersionEndExcluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionEndExcluding

`func (o *NvdCpe) SetVersionEndExcluding(v string)`

SetVersionEndExcluding sets VersionEndExcluding field to given value.

### HasVersionEndExcluding

`func (o *NvdCpe) HasVersionEndExcluding() bool`

HasVersionEndExcluding returns a boolean if a field has been set.

### GetVersionEndIncluding

`func (o *NvdCpe) GetVersionEndIncluding() string`

GetVersionEndIncluding returns the VersionEndIncluding field if non-nil, zero value otherwise.

### GetVersionEndIncludingOk

`func (o *NvdCpe) GetVersionEndIncludingOk() (*string, bool)`

GetVersionEndIncludingOk returns a tuple with the VersionEndIncluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionEndIncluding

`func (o *NvdCpe) SetVersionEndIncluding(v string)`

SetVersionEndIncluding sets VersionEndIncluding field to given value.

### HasVersionEndIncluding

`func (o *NvdCpe) HasVersionEndIncluding() bool`

HasVersionEndIncluding returns a boolean if a field has been set.

### GetVersionStartExcluding

`func (o *NvdCpe) GetVersionStartExcluding() string`

GetVersionStartExcluding returns the VersionStartExcluding field if non-nil, zero value otherwise.

### GetVersionStartExcludingOk

`func (o *NvdCpe) GetVersionStartExcludingOk() (*string, bool)`

GetVersionStartExcludingOk returns a tuple with the VersionStartExcluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionStartExcluding

`func (o *NvdCpe) SetVersionStartExcluding(v string)`

SetVersionStartExcluding sets VersionStartExcluding field to given value.

### HasVersionStartExcluding

`func (o *NvdCpe) HasVersionStartExcluding() bool`

HasVersionStartExcluding returns a boolean if a field has been set.

### GetVersionStartIncluding

`func (o *NvdCpe) GetVersionStartIncluding() string`

GetVersionStartIncluding returns the VersionStartIncluding field if non-nil, zero value otherwise.

### GetVersionStartIncludingOk

`func (o *NvdCpe) GetVersionStartIncludingOk() (*string, bool)`

GetVersionStartIncludingOk returns a tuple with the VersionStartIncluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionStartIncluding

`func (o *NvdCpe) SetVersionStartIncluding(v string)`

SetVersionStartIncluding sets VersionStartIncluding field to given value.

### HasVersionStartIncluding

`func (o *NvdCpe) HasVersionStartIncluding() bool`

HasVersionStartIncluding returns a boolean if a field has been set.

### GetWellFormedName

`func (o *NvdCpe) GetWellFormedName() string`

GetWellFormedName returns the WellFormedName field if non-nil, zero value otherwise.

### GetWellFormedNameOk

`func (o *NvdCpe) GetWellFormedNameOk() (*string, bool)`

GetWellFormedNameOk returns a tuple with the WellFormedName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWellFormedName

`func (o *NvdCpe) SetWellFormedName(v string)`

SetWellFormedName sets WellFormedName field to given value.

### HasWellFormedName

`func (o *NvdCpe) HasWellFormedName() bool`

HasWellFormedName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


