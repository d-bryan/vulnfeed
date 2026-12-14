# CiscoRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdvisoryId** | **string** |  | 
**Affected** | [**[]CveCpe**](CveCpe.md) |  | 
**BugIds** | **[]string** | Cisco bug IDs. | 
**CveId** | **string** |  | 
**CweIds** | **[]string** | CWE IDs, such as CWE-79. | 
**FirstPublished** | Pointer to **time.Time** |  | [optional] 
**LastUpdated** | Pointer to **time.Time** |  | [optional] 
**References** | [**[]CveReference**](CveReference.md) |  | 
**Sir** | Pointer to **string** | Cisco&#39;s Security Impact Rating. | [optional] 
**Summary** | Pointer to **string** |  | [optional] 
**Title** | Pointer to **string** |  | [optional] 

## Methods

### NewCiscoRecord

`func NewCiscoRecord(advisoryId string, affected []CveCpe, bugIds []string, cveId string, cweIds []string, references []CveReference, ) *CiscoRecord`

NewCiscoRecord instantiates a new CiscoRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCiscoRecordWithDefaults

`func NewCiscoRecordWithDefaults() *CiscoRecord`

NewCiscoRecordWithDefaults instantiates a new CiscoRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvisoryId

`func (o *CiscoRecord) GetAdvisoryId() string`

GetAdvisoryId returns the AdvisoryId field if non-nil, zero value otherwise.

### GetAdvisoryIdOk

`func (o *CiscoRecord) GetAdvisoryIdOk() (*string, bool)`

GetAdvisoryIdOk returns a tuple with the AdvisoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvisoryId

`func (o *CiscoRecord) SetAdvisoryId(v string)`

SetAdvisoryId sets AdvisoryId field to given value.


### GetAffected

`func (o *CiscoRecord) GetAffected() []CveCpe`

GetAffected returns the Affected field if non-nil, zero value otherwise.

### GetAffectedOk

`func (o *CiscoRecord) GetAffectedOk() (*[]CveCpe, bool)`

GetAffectedOk returns a tuple with the Affected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffected

`func (o *CiscoRecord) SetAffected(v []CveCpe)`

SetAffected sets Affected field to given value.


### SetAffectedNil

`func (o *CiscoRecord) SetAffectedNil(b bool)`

 SetAffectedNil sets the value for Affected to be an explicit nil

### UnsetAffected
`func (o *CiscoRecord) UnsetAffected()`

UnsetAffected ensures that no value is present for Affected, not even an explicit nil
### GetBugIds

`func (o *CiscoRecord) GetBugIds() []string`

GetBugIds returns the BugIds field if non-nil, zero value otherwise.

### GetBugIdsOk

`func (o *CiscoRecord) GetBugIdsOk() (*[]string, bool)`

GetBugIdsOk returns a tuple with the BugIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBugIds

`func (o *CiscoRecord) SetBugIds(v []string)`

SetBugIds sets BugIds field to given value.


### SetBugIdsNil

`func (o *CiscoRecord) SetBugIdsNil(b bool)`

 SetBugIdsNil sets the value for BugIds to be an explicit nil

### UnsetBugIds
`func (o *CiscoRecord) UnsetBugIds()`

UnsetBugIds ensures that no value is present for BugIds, not even an explicit nil
### GetCveId

`func (o *CiscoRecord) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *CiscoRecord) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *CiscoRecord) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetCweIds

`func (o *CiscoRecord) GetCweIds() []string`

GetCweIds returns the CweIds field if non-nil, zero value otherwise.

### GetCweIdsOk

`func (o *CiscoRecord) GetCweIdsOk() (*[]string, bool)`

GetCweIdsOk returns a tuple with the CweIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCweIds

`func (o *CiscoRecord) SetCweIds(v []string)`

SetCweIds sets CweIds field to given value.


### SetCweIdsNil

`func (o *CiscoRecord) SetCweIdsNil(b bool)`

 SetCweIdsNil sets the value for CweIds to be an explicit nil

### UnsetCweIds
`func (o *CiscoRecord) UnsetCweIds()`

UnsetCweIds ensures that no value is present for CweIds, not even an explicit nil
### GetFirstPublished

`func (o *CiscoRecord) GetFirstPublished() time.Time`

GetFirstPublished returns the FirstPublished field if non-nil, zero value otherwise.

### GetFirstPublishedOk

`func (o *CiscoRecord) GetFirstPublishedOk() (*time.Time, bool)`

GetFirstPublishedOk returns a tuple with the FirstPublished field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstPublished

`func (o *CiscoRecord) SetFirstPublished(v time.Time)`

SetFirstPublished sets FirstPublished field to given value.

### HasFirstPublished

`func (o *CiscoRecord) HasFirstPublished() bool`

HasFirstPublished returns a boolean if a field has been set.

### GetLastUpdated

`func (o *CiscoRecord) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *CiscoRecord) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *CiscoRecord) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.

### HasLastUpdated

`func (o *CiscoRecord) HasLastUpdated() bool`

HasLastUpdated returns a boolean if a field has been set.

### GetReferences

`func (o *CiscoRecord) GetReferences() []CveReference`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *CiscoRecord) GetReferencesOk() (*[]CveReference, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *CiscoRecord) SetReferences(v []CveReference)`

SetReferences sets References field to given value.


### SetReferencesNil

`func (o *CiscoRecord) SetReferencesNil(b bool)`

 SetReferencesNil sets the value for References to be an explicit nil

### UnsetReferences
`func (o *CiscoRecord) UnsetReferences()`

UnsetReferences ensures that no value is present for References, not even an explicit nil
### GetSir

`func (o *CiscoRecord) GetSir() string`

GetSir returns the Sir field if non-nil, zero value otherwise.

### GetSirOk

`func (o *CiscoRecord) GetSirOk() (*string, bool)`

GetSirOk returns a tuple with the Sir field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSir

`func (o *CiscoRecord) SetSir(v string)`

SetSir sets Sir field to given value.

### HasSir

`func (o *CiscoRecord) HasSir() bool`

HasSir returns a boolean if a field has been set.

### GetSummary

`func (o *CiscoRecord) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *CiscoRecord) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *CiscoRecord) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *CiscoRecord) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTitle

`func (o *CiscoRecord) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CiscoRecord) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CiscoRecord) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *CiscoRecord) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


