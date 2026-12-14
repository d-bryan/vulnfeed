# FortinetRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdvisoryId** | **string** |  | 
**AdvisoryUrl** | Pointer to **string** |  | [optional] 
**Cpes** | [**[]CveCpe**](CveCpe.md) |  | 
**CveId** | **string** |  | 
**Cvss3** | Pointer to [**CveCvss3**](CveCvss3.md) |  | [optional] 
**Cwes** | **[]string** | CWE IDs, such as CWE-787. | 
**Descriptions** | Pointer to **string** | The advisory&#39;s description text. | [optional] 
**LastModifiedDate** | Pointer to **time.Time** |  | [optional] 
**PublishedDate** | Pointer to **time.Time** |  | [optional] 
**References** | [**[]CveReference**](CveReference.md) |  | 
**Summary** | Pointer to **string** |  | [optional] 
**Title** | Pointer to **string** |  | [optional] 

## Methods

### NewFortinetRecord

`func NewFortinetRecord(advisoryId string, cpes []CveCpe, cveId string, cwes []string, references []CveReference, ) *FortinetRecord`

NewFortinetRecord instantiates a new FortinetRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFortinetRecordWithDefaults

`func NewFortinetRecordWithDefaults() *FortinetRecord`

NewFortinetRecordWithDefaults instantiates a new FortinetRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvisoryId

`func (o *FortinetRecord) GetAdvisoryId() string`

GetAdvisoryId returns the AdvisoryId field if non-nil, zero value otherwise.

### GetAdvisoryIdOk

`func (o *FortinetRecord) GetAdvisoryIdOk() (*string, bool)`

GetAdvisoryIdOk returns a tuple with the AdvisoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvisoryId

`func (o *FortinetRecord) SetAdvisoryId(v string)`

SetAdvisoryId sets AdvisoryId field to given value.


### GetAdvisoryUrl

`func (o *FortinetRecord) GetAdvisoryUrl() string`

GetAdvisoryUrl returns the AdvisoryUrl field if non-nil, zero value otherwise.

### GetAdvisoryUrlOk

`func (o *FortinetRecord) GetAdvisoryUrlOk() (*string, bool)`

GetAdvisoryUrlOk returns a tuple with the AdvisoryUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvisoryUrl

`func (o *FortinetRecord) SetAdvisoryUrl(v string)`

SetAdvisoryUrl sets AdvisoryUrl field to given value.

### HasAdvisoryUrl

`func (o *FortinetRecord) HasAdvisoryUrl() bool`

HasAdvisoryUrl returns a boolean if a field has been set.

### GetCpes

`func (o *FortinetRecord) GetCpes() []CveCpe`

GetCpes returns the Cpes field if non-nil, zero value otherwise.

### GetCpesOk

`func (o *FortinetRecord) GetCpesOk() (*[]CveCpe, bool)`

GetCpesOk returns a tuple with the Cpes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpes

`func (o *FortinetRecord) SetCpes(v []CveCpe)`

SetCpes sets Cpes field to given value.


### SetCpesNil

`func (o *FortinetRecord) SetCpesNil(b bool)`

 SetCpesNil sets the value for Cpes to be an explicit nil

### UnsetCpes
`func (o *FortinetRecord) UnsetCpes()`

UnsetCpes ensures that no value is present for Cpes, not even an explicit nil
### GetCveId

`func (o *FortinetRecord) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *FortinetRecord) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *FortinetRecord) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetCvss3

`func (o *FortinetRecord) GetCvss3() CveCvss3`

GetCvss3 returns the Cvss3 field if non-nil, zero value otherwise.

### GetCvss3Ok

`func (o *FortinetRecord) GetCvss3Ok() (*CveCvss3, bool)`

GetCvss3Ok returns a tuple with the Cvss3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss3

`func (o *FortinetRecord) SetCvss3(v CveCvss3)`

SetCvss3 sets Cvss3 field to given value.

### HasCvss3

`func (o *FortinetRecord) HasCvss3() bool`

HasCvss3 returns a boolean if a field has been set.

### GetCwes

`func (o *FortinetRecord) GetCwes() []string`

GetCwes returns the Cwes field if non-nil, zero value otherwise.

### GetCwesOk

`func (o *FortinetRecord) GetCwesOk() (*[]string, bool)`

GetCwesOk returns a tuple with the Cwes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCwes

`func (o *FortinetRecord) SetCwes(v []string)`

SetCwes sets Cwes field to given value.


### SetCwesNil

`func (o *FortinetRecord) SetCwesNil(b bool)`

 SetCwesNil sets the value for Cwes to be an explicit nil

### UnsetCwes
`func (o *FortinetRecord) UnsetCwes()`

UnsetCwes ensures that no value is present for Cwes, not even an explicit nil
### GetDescriptions

`func (o *FortinetRecord) GetDescriptions() string`

GetDescriptions returns the Descriptions field if non-nil, zero value otherwise.

### GetDescriptionsOk

`func (o *FortinetRecord) GetDescriptionsOk() (*string, bool)`

GetDescriptionsOk returns a tuple with the Descriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescriptions

`func (o *FortinetRecord) SetDescriptions(v string)`

SetDescriptions sets Descriptions field to given value.

### HasDescriptions

`func (o *FortinetRecord) HasDescriptions() bool`

HasDescriptions returns a boolean if a field has been set.

### GetLastModifiedDate

`func (o *FortinetRecord) GetLastModifiedDate() time.Time`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *FortinetRecord) GetLastModifiedDateOk() (*time.Time, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *FortinetRecord) SetLastModifiedDate(v time.Time)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *FortinetRecord) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.

### GetPublishedDate

`func (o *FortinetRecord) GetPublishedDate() time.Time`

GetPublishedDate returns the PublishedDate field if non-nil, zero value otherwise.

### GetPublishedDateOk

`func (o *FortinetRecord) GetPublishedDateOk() (*time.Time, bool)`

GetPublishedDateOk returns a tuple with the PublishedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishedDate

`func (o *FortinetRecord) SetPublishedDate(v time.Time)`

SetPublishedDate sets PublishedDate field to given value.

### HasPublishedDate

`func (o *FortinetRecord) HasPublishedDate() bool`

HasPublishedDate returns a boolean if a field has been set.

### GetReferences

`func (o *FortinetRecord) GetReferences() []CveReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *FortinetRecord) GetReferencesOk() (*[]CveReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *FortinetRecord) SetReferences(v []CveReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *FortinetRecord) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *FortinetRecord) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil
### GetSummary

`func (o *FortinetRecord) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *FortinetRecord) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *FortinetRecord) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *FortinetRecord) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTitle

`func (o *FortinetRecord) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *FortinetRecord) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *FortinetRecord) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *FortinetRecord) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


