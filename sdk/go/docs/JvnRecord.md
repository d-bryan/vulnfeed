# JvnRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Certs** | [**[]CveCert**](CveCert.md) |  | 
**Cpes** | [**[]CveCpe**](CveCpe.md) |  | 
**CveId** | **string** |  | 
**Cvss2** | Pointer to [**CveCvss2**](CveCvss2.md) |  | [optional] 
**Cvss3** | Pointer to [**CveCvss3**](CveCvss3.md) |  | [optional] 
**JvnId** | **string** | JVN iPedia ID, such as JVNDB-2024-000001. | 
**JvnLink** | Pointer to **string** |  | [optional] 
**LastModifiedDate** | Pointer to **time.Time** |  | [optional] 
**PublishedDate** | Pointer to **time.Time** |  | [optional] 
**References** | [**[]CveReference**](CveReference.md) |  | 
**Summary** | Pointer to **string** |  | [optional] 
**Title** | Pointer to **string** |  | [optional] 

## Methods

### NewJvnRecord

`func NewJvnRecord(certs []CveCert, cpes []CveCpe, cveId string, jvnId string, references []CveReference, ) *JvnRecord`

NewJvnRecord instantiates a new JvnRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJvnRecordWithDefaults

`func NewJvnRecordWithDefaults() *JvnRecord`

NewJvnRecordWithDefaults instantiates a new JvnRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCerts

`func (o *JvnRecord) GetCerts() []CveCert`

GetCerts returns the Certs field if non-nil, zero value otherwise.

### GetCertsOk

`func (o *JvnRecord) GetCertsOk() (*[]CveCert, bool)`

GetCertsOk returns a tuple with the Certs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCerts

`func (o *JvnRecord) SetCerts(v []CveCert)`

SetCerts sets Certs field to given value.


### SetCertsNil

`func (o *JvnRecord) SetCertsNil(b bool)`

 SetCertsNil sets the value for Certs to be an explicit nil

### UnsetCerts
`func (o *JvnRecord) UnsetCerts()`

UnsetCerts ensures that no value is present for Certs, not even an explicit nil
### GetCpes

`func (o *JvnRecord) GetCpes() []CveCpe`

GetCpes returns the Cpes field if non-nil, zero value otherwise.

### GetCpesOk

`func (o *JvnRecord) GetCpesOk() (*[]CveCpe, bool)`

GetCpesOk returns a tuple with the Cpes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpes

`func (o *JvnRecord) SetCpes(v []CveCpe)`

SetCpes sets Cpes field to given value.


### SetCpesNil

`func (o *JvnRecord) SetCpesNil(b bool)`

 SetCpesNil sets the value for Cpes to be an explicit nil

### UnsetCpes
`func (o *JvnRecord) UnsetCpes()`

UnsetCpes ensures that no value is present for Cpes, not even an explicit nil
### GetCveId

`func (o *JvnRecord) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *JvnRecord) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *JvnRecord) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetCvss2

`func (o *JvnRecord) GetCvss2() CveCvss2`

GetCvss2 returns the Cvss2 field if non-nil, zero value otherwise.

### GetCvss2Ok

`func (o *JvnRecord) GetCvss2Ok() (*CveCvss2, bool)`

GetCvss2Ok returns a tuple with the Cvss2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss2

`func (o *JvnRecord) SetCvss2(v CveCvss2)`

SetCvss2 sets Cvss2 field to given value.

### HasCvss2

`func (o *JvnRecord) HasCvss2() bool`

HasCvss2 returns a boolean if a field has been set.

### GetCvss3

`func (o *JvnRecord) GetCvss3() CveCvss3`

GetCvss3 returns the Cvss3 field if non-nil, zero value otherwise.

### GetCvss3Ok

`func (o *JvnRecord) GetCvss3Ok() (*CveCvss3, bool)`

GetCvss3Ok returns a tuple with the Cvss3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss3

`func (o *JvnRecord) SetCvss3(v CveCvss3)`

SetCvss3 sets Cvss3 field to given value.

### HasCvss3

`func (o *JvnRecord) HasCvss3() bool`

HasCvss3 returns a boolean if a field has been set.

### GetJvnId

`func (o *JvnRecord) GetJvnId() string`

GetJvnId returns the JvnId field if non-nil, zero value otherwise.

### GetJvnIdOk

`func (o *JvnRecord) GetJvnIdOk() (*string, bool)`

GetJvnIdOk returns a tuple with the JvnId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJvnId

`func (o *JvnRecord) SetJvnId(v string)`

SetJvnId sets JvnId field to given value.


### GetJvnLink

`func (o *JvnRecord) GetJvnLink() string`

GetJvnLink returns the JvnLink field if non-nil, zero value otherwise.

### GetJvnLinkOk

`func (o *JvnRecord) GetJvnLinkOk() (*string, bool)`

GetJvnLinkOk returns a tuple with the JvnLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJvnLink

`func (o *JvnRecord) SetJvnLink(v string)`

SetJvnLink sets JvnLink field to given value.

### HasJvnLink

`func (o *JvnRecord) HasJvnLink() bool`

HasJvnLink returns a boolean if a field has been set.

### GetLastModifiedDate

`func (o *JvnRecord) GetLastModifiedDate() time.Time`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *JvnRecord) GetLastModifiedDateOk() (*time.Time, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *JvnRecord) SetLastModifiedDate(v time.Time)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *JvnRecord) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.

### GetPublishedDate

`func (o *JvnRecord) GetPublishedDate() time.Time`

GetPublishedDate returns the PublishedDate field if non-nil, zero value otherwise.

### GetPublishedDateOk

`func (o *JvnRecord) GetPublishedDateOk() (*time.Time, bool)`

GetPublishedDateOk returns a tuple with the PublishedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishedDate

`func (o *JvnRecord) SetPublishedDate(v time.Time)`

SetPublishedDate sets PublishedDate field to given value.

### HasPublishedDate

`func (o *JvnRecord) HasPublishedDate() bool`

HasPublishedDate returns a boolean if a field has been set.

### GetReferences

`func (o *JvnRecord) GetReferences() []CveReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *JvnRecord) GetReferencesOk() (*[]CveReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *JvnRecord) SetReferences(v []CveReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *JvnRecord) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *JvnRecord) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil
### GetSummary

`func (o *JvnRecord) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *JvnRecord) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *JvnRecord) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *JvnRecord) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTitle

`func (o *JvnRecord) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *JvnRecord) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *JvnRecord) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *JvnRecord) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


