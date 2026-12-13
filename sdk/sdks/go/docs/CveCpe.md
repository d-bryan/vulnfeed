# CveCpe

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Edition** | Pointer to **string** |  | [optional] 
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

### NewCveCpe

`func NewCveCpe() *CveCpe`

NewCveCpe instantiates a new CveCpe object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveCpeWithDefaults

`func NewCveCpeWithDefaults() *CveCpe`

NewCveCpeWithDefaults instantiates a new CveCpe object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEdition

`func (o *CveCpe) GetEdition() string`

GetEdition returns the Edition field if non-nil, zero value otherwise.

### GetEditionOk

`func (o *CveCpe) GetEditionOk() (*string, bool)`

GetEditionOk returns a tuple with the Edition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEdition

`func (o *CveCpe) SetEdition(v string)`

SetEdition sets Edition field to given value.

### HasEdition

`func (o *CveCpe) HasEdition() bool`

HasEdition returns a boolean if a field has been set.

### GetFormattedString

`func (o *CveCpe) GetFormattedString() string`

GetFormattedString returns the FormattedString field if non-nil, zero value otherwise.

### GetFormattedStringOk

`func (o *CveCpe) GetFormattedStringOk() (*string, bool)`

GetFormattedStringOk returns a tuple with the FormattedString field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormattedString

`func (o *CveCpe) SetFormattedString(v string)`

SetFormattedString sets FormattedString field to given value.

### HasFormattedString

`func (o *CveCpe) HasFormattedString() bool`

HasFormattedString returns a boolean if a field has been set.

### GetLanguage

`func (o *CveCpe) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *CveCpe) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *CveCpe) SetLanguage(v string)`

SetLanguage sets Language field to given value.

### HasLanguage

`func (o *CveCpe) HasLanguage() bool`

HasLanguage returns a boolean if a field has been set.

### GetOther

`func (o *CveCpe) GetOther() string`

GetOther returns the Other field if non-nil, zero value otherwise.

### GetOtherOk

`func (o *CveCpe) GetOtherOk() (*string, bool)`

GetOtherOk returns a tuple with the Other field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOther

`func (o *CveCpe) SetOther(v string)`

SetOther sets Other field to given value.

### HasOther

`func (o *CveCpe) HasOther() bool`

HasOther returns a boolean if a field has been set.

### GetPart

`func (o *CveCpe) GetPart() string`

GetPart returns the Part field if non-nil, zero value otherwise.

### GetPartOk

`func (o *CveCpe) GetPartOk() (*string, bool)`

GetPartOk returns a tuple with the Part field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPart

`func (o *CveCpe) SetPart(v string)`

SetPart sets Part field to given value.

### HasPart

`func (o *CveCpe) HasPart() bool`

HasPart returns a boolean if a field has been set.

### GetProduct

`func (o *CveCpe) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *CveCpe) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *CveCpe) SetProduct(v string)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *CveCpe) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetSoftwareEdition

`func (o *CveCpe) GetSoftwareEdition() string`

GetSoftwareEdition returns the SoftwareEdition field if non-nil, zero value otherwise.

### GetSoftwareEditionOk

`func (o *CveCpe) GetSoftwareEditionOk() (*string, bool)`

GetSoftwareEditionOk returns a tuple with the SoftwareEdition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareEdition

`func (o *CveCpe) SetSoftwareEdition(v string)`

SetSoftwareEdition sets SoftwareEdition field to given value.

### HasSoftwareEdition

`func (o *CveCpe) HasSoftwareEdition() bool`

HasSoftwareEdition returns a boolean if a field has been set.

### GetTargetHw

`func (o *CveCpe) GetTargetHw() string`

GetTargetHw returns the TargetHw field if non-nil, zero value otherwise.

### GetTargetHwOk

`func (o *CveCpe) GetTargetHwOk() (*string, bool)`

GetTargetHwOk returns a tuple with the TargetHw field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetHw

`func (o *CveCpe) SetTargetHw(v string)`

SetTargetHw sets TargetHw field to given value.

### HasTargetHw

`func (o *CveCpe) HasTargetHw() bool`

HasTargetHw returns a boolean if a field has been set.

### GetTargetSw

`func (o *CveCpe) GetTargetSw() string`

GetTargetSw returns the TargetSw field if non-nil, zero value otherwise.

### GetTargetSwOk

`func (o *CveCpe) GetTargetSwOk() (*string, bool)`

GetTargetSwOk returns a tuple with the TargetSw field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetSw

`func (o *CveCpe) SetTargetSw(v string)`

SetTargetSw sets TargetSw field to given value.

### HasTargetSw

`func (o *CveCpe) HasTargetSw() bool`

HasTargetSw returns a boolean if a field has been set.

### GetUpdate

`func (o *CveCpe) GetUpdate() string`

GetUpdate returns the Update field if non-nil, zero value otherwise.

### GetUpdateOk

`func (o *CveCpe) GetUpdateOk() (*string, bool)`

GetUpdateOk returns a tuple with the Update field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdate

`func (o *CveCpe) SetUpdate(v string)`

SetUpdate sets Update field to given value.

### HasUpdate

`func (o *CveCpe) HasUpdate() bool`

HasUpdate returns a boolean if a field has been set.

### GetUri

`func (o *CveCpe) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *CveCpe) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *CveCpe) SetUri(v string)`

SetUri sets Uri field to given value.

### HasUri

`func (o *CveCpe) HasUri() bool`

HasUri returns a boolean if a field has been set.

### GetVendor

`func (o *CveCpe) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *CveCpe) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *CveCpe) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *CveCpe) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### GetVersion

`func (o *CveCpe) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *CveCpe) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *CveCpe) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *CveCpe) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVersionEndExcluding

`func (o *CveCpe) GetVersionEndExcluding() string`

GetVersionEndExcluding returns the VersionEndExcluding field if non-nil, zero value otherwise.

### GetVersionEndExcludingOk

`func (o *CveCpe) GetVersionEndExcludingOk() (*string, bool)`

GetVersionEndExcludingOk returns a tuple with the VersionEndExcluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionEndExcluding

`func (o *CveCpe) SetVersionEndExcluding(v string)`

SetVersionEndExcluding sets VersionEndExcluding field to given value.

### HasVersionEndExcluding

`func (o *CveCpe) HasVersionEndExcluding() bool`

HasVersionEndExcluding returns a boolean if a field has been set.

### GetVersionEndIncluding

`func (o *CveCpe) GetVersionEndIncluding() string`

GetVersionEndIncluding returns the VersionEndIncluding field if non-nil, zero value otherwise.

### GetVersionEndIncludingOk

`func (o *CveCpe) GetVersionEndIncludingOk() (*string, bool)`

GetVersionEndIncludingOk returns a tuple with the VersionEndIncluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionEndIncluding

`func (o *CveCpe) SetVersionEndIncluding(v string)`

SetVersionEndIncluding sets VersionEndIncluding field to given value.

### HasVersionEndIncluding

`func (o *CveCpe) HasVersionEndIncluding() bool`

HasVersionEndIncluding returns a boolean if a field has been set.

### GetVersionStartExcluding

`func (o *CveCpe) GetVersionStartExcluding() string`

GetVersionStartExcluding returns the VersionStartExcluding field if non-nil, zero value otherwise.

### GetVersionStartExcludingOk

`func (o *CveCpe) GetVersionStartExcludingOk() (*string, bool)`

GetVersionStartExcludingOk returns a tuple with the VersionStartExcluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionStartExcluding

`func (o *CveCpe) SetVersionStartExcluding(v string)`

SetVersionStartExcluding sets VersionStartExcluding field to given value.

### HasVersionStartExcluding

`func (o *CveCpe) HasVersionStartExcluding() bool`

HasVersionStartExcluding returns a boolean if a field has been set.

### GetVersionStartIncluding

`func (o *CveCpe) GetVersionStartIncluding() string`

GetVersionStartIncluding returns the VersionStartIncluding field if non-nil, zero value otherwise.

### GetVersionStartIncludingOk

`func (o *CveCpe) GetVersionStartIncludingOk() (*string, bool)`

GetVersionStartIncludingOk returns a tuple with the VersionStartIncluding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionStartIncluding

`func (o *CveCpe) SetVersionStartIncluding(v string)`

SetVersionStartIncluding sets VersionStartIncluding field to given value.

### HasVersionStartIncluding

`func (o *CveCpe) HasVersionStartIncluding() bool`

HasVersionStartIncluding returns a boolean if a field has been set.

### GetWellFormedName

`func (o *CveCpe) GetWellFormedName() string`

GetWellFormedName returns the WellFormedName field if non-nil, zero value otherwise.

### GetWellFormedNameOk

`func (o *CveCpe) GetWellFormedNameOk() (*string, bool)`

GetWellFormedNameOk returns a tuple with the WellFormedName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWellFormedName

`func (o *CveCpe) SetWellFormedName(v string)`

SetWellFormedName sets WellFormedName field to given value.

### HasWellFormedName

`func (o *CveCpe) HasWellFormedName() bool`

HasWellFormedName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


