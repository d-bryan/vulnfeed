# CveDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cisco** | [**[]CiscoRecord**](CiscoRecord.md) | Records from Cisco security advisories. | 
**CveId** | **string** | The CVE ID, such as CVE-2024-3400. | 
**Euvd** | [**[]EuvdRecord**](EuvdRecord.md) | Records from ENISA&#39;s EUVD. | 
**Fortinet** | [**[]FortinetRecord**](FortinetRecord.md) | Records from FortiGuard PSIRT advisories. | 
**Jvn** | [**[]JvnRecord**](JvnRecord.md) | Records from JVN iPedia. | 
**Mitre** | [**[]MitreRecord**](MitreRecord.md) | Records from the CVE Program&#39;s cvelistV5 (core subset). | 
**Nvd** | [**[]NvdRecord**](NvdRecord.md) | Records from the NVD feed. | 
**Paloalto** | [**[]PaloaltoRecord**](PaloaltoRecord.md) | Records from Palo Alto Networks security advisories. | 
**Vulncheck** | [**[]VulnCheckRecord**](VulnCheckRecord.md) | Records from VulnCheck&#39;s NVD++ feed. | 

## Methods

### NewCveDetail

`func NewCveDetail(cisco []CiscoRecord, cveId string, euvd []EuvdRecord, fortinet []FortinetRecord, jvn []JvnRecord, mitre []MitreRecord, nvd []NvdRecord, paloalto []PaloaltoRecord, vulncheck []VulnCheckRecord, ) *CveDetail`

NewCveDetail instantiates a new CveDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveDetailWithDefaults

`func NewCveDetailWithDefaults() *CveDetail`

NewCveDetailWithDefaults instantiates a new CveDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCisco

`func (o *CveDetail) GetCisco() []CiscoRecord`

GetCisco returns the Cisco field if non-nil, zero value otherwise.

### GetCiscoOk

`func (o *CveDetail) GetCiscoOk() (*[]CiscoRecord, bool)`

GetCiscoOk returns a tuple with the Cisco field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCisco

`func (o *CveDetail) SetCisco(v []CiscoRecord)`

SetCisco sets Cisco field to given value.


### SetCiscoNil

`func (o *CveDetail) SetCiscoNil(b bool)`

 SetCiscoNil sets the value for Cisco to be an explicit nil

### UnsetCisco
`func (o *CveDetail) UnsetCisco()`

UnsetCisco ensures that no value is present for Cisco, not even an explicit nil
### GetCveId

`func (o *CveDetail) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *CveDetail) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *CveDetail) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetEuvd

`func (o *CveDetail) GetEuvd() []EuvdRecord`

GetEuvd returns the Euvd field if non-nil, zero value otherwise.

### GetEuvdOk

`func (o *CveDetail) GetEuvdOk() (*[]EuvdRecord, bool)`

GetEuvdOk returns a tuple with the Euvd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEuvd

`func (o *CveDetail) SetEuvd(v []EuvdRecord)`

SetEuvd sets Euvd field to given value.


### SetEuvdNil

`func (o *CveDetail) SetEuvdNil(b bool)`

 SetEuvdNil sets the value for Euvd to be an explicit nil

### UnsetEuvd
`func (o *CveDetail) UnsetEuvd()`

UnsetEuvd ensures that no value is present for Euvd, not even an explicit nil
### GetFortinet

`func (o *CveDetail) GetFortinet() []FortinetRecord`

GetFortinet returns the Fortinet field if non-nil, zero value otherwise.

### GetFortinetOk

`func (o *CveDetail) GetFortinetOk() (*[]FortinetRecord, bool)`

GetFortinetOk returns a tuple with the Fortinet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFortinet

`func (o *CveDetail) SetFortinet(v []FortinetRecord)`

SetFortinet sets Fortinet field to given value.


### SetFortinetNil

`func (o *CveDetail) SetFortinetNil(b bool)`

 SetFortinetNil sets the value for Fortinet to be an explicit nil

### UnsetFortinet
`func (o *CveDetail) UnsetFortinet()`

UnsetFortinet ensures that no value is present for Fortinet, not even an explicit nil
### GetJvn

`func (o *CveDetail) GetJvn() []JvnRecord`

GetJvn returns the Jvn field if non-nil, zero value otherwise.

### GetJvnOk

`func (o *CveDetail) GetJvnOk() (*[]JvnRecord, bool)`

GetJvnOk returns a tuple with the Jvn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJvn

`func (o *CveDetail) SetJvn(v []JvnRecord)`

SetJvn sets Jvn field to given value.


### SetJvnNil

`func (o *CveDetail) SetJvnNil(b bool)`

 SetJvnNil sets the value for Jvn to be an explicit nil

### UnsetJvn
`func (o *CveDetail) UnsetJvn()`

UnsetJvn ensures that no value is present for Jvn, not even an explicit nil
### GetMitre

`func (o *CveDetail) GetMitre() []MitreRecord`

GetMitre returns the Mitre field if non-nil, zero value otherwise.

### GetMitreOk

`func (o *CveDetail) GetMitreOk() (*[]MitreRecord, bool)`

GetMitreOk returns a tuple with the Mitre field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMitre

`func (o *CveDetail) SetMitre(v []MitreRecord)`

SetMitre sets Mitre field to given value.


### SetMitreNil

`func (o *CveDetail) SetMitreNil(b bool)`

 SetMitreNil sets the value for Mitre to be an explicit nil

### UnsetMitre
`func (o *CveDetail) UnsetMitre()`

UnsetMitre ensures that no value is present for Mitre, not even an explicit nil
### GetNvd

`func (o *CveDetail) GetNvd() []NvdRecord`

GetNvd returns the Nvd field if non-nil, zero value otherwise.

### GetNvdOk

`func (o *CveDetail) GetNvdOk() (*[]NvdRecord, bool)`

GetNvdOk returns a tuple with the Nvd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNvd

`func (o *CveDetail) SetNvd(v []NvdRecord)`

SetNvd sets Nvd field to given value.


### SetNvdNil

`func (o *CveDetail) SetNvdNil(b bool)`

 SetNvdNil sets the value for Nvd to be an explicit nil

### UnsetNvd
`func (o *CveDetail) UnsetNvd()`

UnsetNvd ensures that no value is present for Nvd, not even an explicit nil
### GetPaloalto

`func (o *CveDetail) GetPaloalto() []PaloaltoRecord`

GetPaloalto returns the Paloalto field if non-nil, zero value otherwise.

### GetPaloaltoOk

`func (o *CveDetail) GetPaloaltoOk() (*[]PaloaltoRecord, bool)`

GetPaloaltoOk returns a tuple with the Paloalto field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaloalto

`func (o *CveDetail) SetPaloalto(v []PaloaltoRecord)`

SetPaloalto sets Paloalto field to given value.


### SetPaloaltoNil

`func (o *CveDetail) SetPaloaltoNil(b bool)`

 SetPaloaltoNil sets the value for Paloalto to be an explicit nil

### UnsetPaloalto
`func (o *CveDetail) UnsetPaloalto()`

UnsetPaloalto ensures that no value is present for Paloalto, not even an explicit nil
### GetVulncheck

`func (o *CveDetail) GetVulncheck() []VulnCheckRecord`

GetVulncheck returns the Vulncheck field if non-nil, zero value otherwise.

### GetVulncheckOk

`func (o *CveDetail) GetVulncheckOk() (*[]VulnCheckRecord, bool)`

GetVulncheckOk returns a tuple with the Vulncheck field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulncheck

`func (o *CveDetail) SetVulncheck(v []VulnCheckRecord)`

SetVulncheck sets Vulncheck field to given value.


### SetVulncheckNil

`func (o *CveDetail) SetVulncheckNil(b bool)`

 SetVulncheckNil sets the value for Vulncheck to be an explicit nil

### UnsetVulncheck
`func (o *CveDetail) UnsetVulncheck()`

UnsetVulncheck ensures that no value is present for Vulncheck, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


