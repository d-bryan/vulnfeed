# VulnCheckRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Certs** | [**[]CveCert**](CveCert.md) |  | 
**Cpes** | [**[]CveCpe**](CveCpe.md) |  | 
**CveId** | **string** |  | 
**Cvss2** | [**[]CveCvss2**](CveCvss2.md) |  | 
**Cvss3** | [**[]CveCvss3**](CveCvss3.md) |  | 
**Cvss40** | [**[]CveCvss40**](CveCvss40.md) |  | 
**Cwes** | [**[]CveCwe**](CveCwe.md) |  | 
**Descriptions** | [**[]CveDescription**](CveDescription.md) |  | 
**LastModifiedDate** | Pointer to **time.Time** |  | [optional] 
**PublishedDate** | Pointer to **time.Time** |  | [optional] 
**References** | [**[]CveReference**](CveReference.md) |  | 

## Methods

### NewVulnCheckRecord

`func NewVulnCheckRecord(certs []CveCert, cpes []CveCpe, cveId string, cvss2 []CveCvss2, cvss3 []CveCvss3, cvss40 []CveCvss40, cwes []CveCwe, descriptions []CveDescription, references []CveReference, ) *VulnCheckRecord`

NewVulnCheckRecord instantiates a new VulnCheckRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVulnCheckRecordWithDefaults

`func NewVulnCheckRecordWithDefaults() *VulnCheckRecord`

NewVulnCheckRecordWithDefaults instantiates a new VulnCheckRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCerts

`func (o *VulnCheckRecord) GetCerts() []CveCert`

GetCerts returns the Certs field if non-nil, zero value otherwise.

### GetCertsOk

`func (o *VulnCheckRecord) GetCertsOk() (*[]CveCert, bool)`

GetCertsOk returns a tuple with the Certs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCerts

`func (o *VulnCheckRecord) SetCerts(v []CveCert)`

SetCerts sets Certs field to given value.


### SetCertsNil

`func (o *VulnCheckRecord) SetCertsNil(b bool)`

 SetCertsNil sets the value for Certs to be an explicit nil

### UnsetCerts
`func (o *VulnCheckRecord) UnsetCerts()`

UnsetCerts ensures that no value is present for Certs, not even an explicit nil
### GetCpes

`func (o *VulnCheckRecord) GetCpes() []CveCpe`

GetCpes returns the Cpes field if non-nil, zero value otherwise.

### GetCpesOk

`func (o *VulnCheckRecord) GetCpesOk() (*[]CveCpe, bool)`

GetCpesOk returns a tuple with the Cpes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpes

`func (o *VulnCheckRecord) SetCpes(v []CveCpe)`

SetCpes sets Cpes field to given value.


### SetCpesNil

`func (o *VulnCheckRecord) SetCpesNil(b bool)`

 SetCpesNil sets the value for Cpes to be an explicit nil

### UnsetCpes
`func (o *VulnCheckRecord) UnsetCpes()`

UnsetCpes ensures that no value is present for Cpes, not even an explicit nil
### GetCveId

`func (o *VulnCheckRecord) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *VulnCheckRecord) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *VulnCheckRecord) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetCvss2

`func (o *VulnCheckRecord) GetCvss2() []CveCvss2`

GetCvss2 returns the Cvss2 field if non-nil, zero value otherwise.

### GetCvss2Ok

`func (o *VulnCheckRecord) GetCvss2Ok() (*[]CveCvss2, bool)`

GetCvss2Ok returns a tuple with the Cvss2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss2

`func (o *VulnCheckRecord) SetCvss2(v []CveCvss2)`

SetCvss2 sets Cvss2 field to given value.


### SetCvss2Nil

`func (o *VulnCheckRecord) SetCvss2Nil(b bool)`

 SetCvss2Nil sets the value for Cvss2 to be an explicit nil

### UnsetCvss2
`func (o *VulnCheckRecord) UnsetCvss2()`

UnsetCvss2 ensures that no value is present for Cvss2, not even an explicit nil
### GetCvss3

`func (o *VulnCheckRecord) GetCvss3() []CveCvss3`

GetCvss3 returns the Cvss3 field if non-nil, zero value otherwise.

### GetCvss3Ok

`func (o *VulnCheckRecord) GetCvss3Ok() (*[]CveCvss3, bool)`

GetCvss3Ok returns a tuple with the Cvss3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss3

`func (o *VulnCheckRecord) SetCvss3(v []CveCvss3)`

SetCvss3 sets Cvss3 field to given value.


### SetCvss3Nil

`func (o *VulnCheckRecord) SetCvss3Nil(b bool)`

 SetCvss3Nil sets the value for Cvss3 to be an explicit nil

### UnsetCvss3
`func (o *VulnCheckRecord) UnsetCvss3()`

UnsetCvss3 ensures that no value is present for Cvss3, not even an explicit nil
### GetCvss40

`func (o *VulnCheckRecord) GetCvss40() []CveCvss40`

GetCvss40 returns the Cvss40 field if non-nil, zero value otherwise.

### GetCvss40Ok

`func (o *VulnCheckRecord) GetCvss40Ok() (*[]CveCvss40, bool)`

GetCvss40Ok returns a tuple with the Cvss40 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss40

`func (o *VulnCheckRecord) SetCvss40(v []CveCvss40)`

SetCvss40 sets Cvss40 field to given value.


### SetCvss40Nil

`func (o *VulnCheckRecord) SetCvss40Nil(b bool)`

 SetCvss40Nil sets the value for Cvss40 to be an explicit nil

### UnsetCvss40
`func (o *VulnCheckRecord) UnsetCvss40()`

UnsetCvss40 ensures that no value is present for Cvss40, not even an explicit nil
### GetCwes

`func (o *VulnCheckRecord) GetCwes() []CveCwe`

GetCwes returns the Cwes field if non-nil, zero value otherwise.

### GetCwesOk

`func (o *VulnCheckRecord) GetCwesOk() (*[]CveCwe, bool)`

GetCwesOk returns a tuple with the Cwes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCwes

`func (o *VulnCheckRecord) SetCwes(v []CveCwe)`

SetCwes sets Cwes field to given value.


### SetCwesNil

`func (o *VulnCheckRecord) SetCwesNil(b bool)`

 SetCwesNil sets the value for Cwes to be an explicit nil

### UnsetCwes
`func (o *VulnCheckRecord) UnsetCwes()`

UnsetCwes ensures that no value is present for Cwes, not even an explicit nil
### GetDescriptions

`func (o *VulnCheckRecord) GetDescriptions() []CveDescription`

GetDescriptions returns the Descriptions field if non-nil, zero value otherwise.

### GetDescriptionsOk

`func (o *VulnCheckRecord) GetDescriptionsOk() (*[]CveDescription, bool)`

GetDescriptionsOk returns a tuple with the Descriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescriptions

`func (o *VulnCheckRecord) SetDescriptions(v []CveDescription)`

SetDescriptions sets Descriptions field to given value.


### SetDescriptionsNil

`func (o *VulnCheckRecord) SetDescriptionsNil(b bool)`

 SetDescriptionsNil sets the value for Descriptions to be an explicit nil

### UnsetDescriptions
`func (o *VulnCheckRecord) UnsetDescriptions()`

UnsetDescriptions ensures that no value is present for Descriptions, not even an explicit nil
### GetLastModifiedDate

`func (o *VulnCheckRecord) GetLastModifiedDate() time.Time`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *VulnCheckRecord) GetLastModifiedDateOk() (*time.Time, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *VulnCheckRecord) SetLastModifiedDate(v time.Time)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *VulnCheckRecord) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.

### GetPublishedDate

`func (o *VulnCheckRecord) GetPublishedDate() time.Time`

GetPublishedDate returns the PublishedDate field if non-nil, zero value otherwise.

### GetPublishedDateOk

`func (o *VulnCheckRecord) GetPublishedDateOk() (*time.Time, bool)`

GetPublishedDateOk returns a tuple with the PublishedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishedDate

`func (o *VulnCheckRecord) SetPublishedDate(v time.Time)`

SetPublishedDate sets PublishedDate field to given value.

### HasPublishedDate

`func (o *VulnCheckRecord) HasPublishedDate() bool`

HasPublishedDate returns a boolean if a field has been set.

### GetReferences

`func (o *VulnCheckRecord) GetReferences() []CveReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *VulnCheckRecord) GetReferencesOk() (*[]CveReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *VulnCheckRecord) SetReferences(v []CveReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *VulnCheckRecord) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *VulnCheckRecord) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


