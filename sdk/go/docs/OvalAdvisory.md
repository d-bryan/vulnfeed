# OvalAdvisory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AffectedCpes** | **[]string** | CPEs of the affected products. | 
**AffectedRepository** | Pointer to **string** | The repository the fix is in, for Amazon Linux&#39;s extras and livepatch, such as amzn2extra-nginx1. | [optional] 
**AffectedResolutions** | [**[]OvalResolution**](OvalResolution.md) | Red Hat&#39;s resolution states, such as Will not fix, with their components. | 
**Bugzillas** | [**[]OvalBugzilla**](OvalBugzilla.md) | Bug reports the advisory names. | 
**Cves** | [**[]OvalCve**](OvalCve.md) | The CVEs the advisory names. A feed may list one more than once. | 
**Issued** | Pointer to **time.Time** | When the advisory was issued, in RFC 3339; absent when the feed gives no date. | [optional] 
**Severity** | Pointer to **string** | Severity as the feed states it, such as Important or MODERATE. | [optional] 
**Updated** | Pointer to **time.Time** | When the advisory was last updated, in RFC 3339; absent when the feed gives no date. | [optional] 

## Methods

### NewOvalAdvisory

`func NewOvalAdvisory(affectedCpes []string, affectedResolutions []OvalResolution, bugzillas []OvalBugzilla, cves []OvalCve, ) *OvalAdvisory`

NewOvalAdvisory instantiates a new OvalAdvisory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalAdvisoryWithDefaults

`func NewOvalAdvisoryWithDefaults() *OvalAdvisory`

NewOvalAdvisoryWithDefaults instantiates a new OvalAdvisory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAffectedCpes

`func (o *OvalAdvisory) GetAffectedCpes() []string`

GetAffectedCpes returns the AffectedCpes field if non-nil, zero value otherwise.

### GetAffectedCpesOk

`func (o *OvalAdvisory) GetAffectedCpesOk() (*[]string, bool)`

GetAffectedCpesOk returns a tuple with the AffectedCpes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedCpes

`func (o *OvalAdvisory) SetAffectedCpes(v []string)`

SetAffectedCpes sets AffectedCpes field to given value.


### SetAffectedCpesNil

`func (o *OvalAdvisory) SetAffectedCpesNil(b bool)`

 SetAffectedCpesNil sets the value for AffectedCpes to be an explicit nil

### UnsetAffectedCpes
`func (o *OvalAdvisory) UnsetAffectedCpes()`

UnsetAffectedCpes ensures that no value is present for AffectedCpes, not even an explicit nil
### GetAffectedRepository

`func (o *OvalAdvisory) GetAffectedRepository() string`

GetAffectedRepository returns the AffectedRepository field if non-nil, zero value otherwise.

### GetAffectedRepositoryOk

`func (o *OvalAdvisory) GetAffectedRepositoryOk() (*string, bool)`

GetAffectedRepositoryOk returns a tuple with the AffectedRepository field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedRepository

`func (o *OvalAdvisory) SetAffectedRepository(v string)`

SetAffectedRepository sets AffectedRepository field to given value.

### HasAffectedRepository

`func (o *OvalAdvisory) HasAffectedRepository() bool`

HasAffectedRepository returns a boolean if a field has been set.

### GetAffectedResolutions

`func (o *OvalAdvisory) GetAffectedResolutions() []OvalResolution`

GetAffectedResolutions returns the AffectedResolutions field if non-nil, zero value otherwise.

### GetAffectedResolutionsOk

`func (o *OvalAdvisory) GetAffectedResolutionsOk() (*[]OvalResolution, bool)`

GetAffectedResolutionsOk returns a tuple with the AffectedResolutions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedResolutions

`func (o *OvalAdvisory) SetAffectedResolutions(v []OvalResolution)`

SetAffectedResolutions sets AffectedResolutions field to given value.


### SetAffectedResolutionsNil

`func (o *OvalAdvisory) SetAffectedResolutionsNil(b bool)`

 SetAffectedResolutionsNil sets the value for AffectedResolutions to be an explicit nil

### UnsetAffectedResolutions
`func (o *OvalAdvisory) UnsetAffectedResolutions()`

UnsetAffectedResolutions ensures that no value is present for AffectedResolutions, not even an explicit nil
### GetBugzillas

`func (o *OvalAdvisory) GetBugzillas() []OvalBugzilla`

GetBugzillas returns the Bugzillas field if non-nil, zero value otherwise.

### GetBugzillasOk

`func (o *OvalAdvisory) GetBugzillasOk() (*[]OvalBugzilla, bool)`

GetBugzillasOk returns a tuple with the Bugzillas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBugzillas

`func (o *OvalAdvisory) SetBugzillas(v []OvalBugzilla)`

SetBugzillas sets Bugzillas field to given value.


### SetBugzillasNil

`func (o *OvalAdvisory) SetBugzillasNil(b bool)`

 SetBugzillasNil sets the value for Bugzillas to be an explicit nil

### UnsetBugzillas
`func (o *OvalAdvisory) UnsetBugzillas()`

UnsetBugzillas ensures that no value is present for Bugzillas, not even an explicit nil
### GetCves

`func (o *OvalAdvisory) GetCves() []OvalCve`

GetCves returns the Cves field if non-nil, zero value otherwise.

### GetCvesOk

`func (o *OvalAdvisory) GetCvesOk() (*[]OvalCve, bool)`

GetCvesOk returns a tuple with the Cves field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCves

`func (o *OvalAdvisory) SetCves(v []OvalCve)`

SetCves sets Cves field to given value.


### SetCvesNil

`func (o *OvalAdvisory) SetCvesNil(b bool)`

 SetCvesNil sets the value for Cves to be an explicit nil

### UnsetCves
`func (o *OvalAdvisory) UnsetCves()`

UnsetCves ensures that no value is present for Cves, not even an explicit nil
### GetIssued

`func (o *OvalAdvisory) GetIssued() time.Time`

GetIssued returns the Issued field if non-nil, zero value otherwise.

### GetIssuedOk

`func (o *OvalAdvisory) GetIssuedOk() (*time.Time, bool)`

GetIssuedOk returns a tuple with the Issued field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssued

`func (o *OvalAdvisory) SetIssued(v time.Time)`

SetIssued sets Issued field to given value.

### HasIssued

`func (o *OvalAdvisory) HasIssued() bool`

HasIssued returns a boolean if a field has been set.

### GetSeverity

`func (o *OvalAdvisory) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *OvalAdvisory) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *OvalAdvisory) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *OvalAdvisory) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### GetUpdated

`func (o *OvalAdvisory) GetUpdated() time.Time`

GetUpdated returns the Updated field if non-nil, zero value otherwise.

### GetUpdatedOk

`func (o *OvalAdvisory) GetUpdatedOk() (*time.Time, bool)`

GetUpdatedOk returns a tuple with the Updated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdated

`func (o *OvalAdvisory) SetUpdated(v time.Time)`

SetUpdated sets Updated field to given value.

### HasUpdated

`func (o *OvalAdvisory) HasUpdated() bool`

HasUpdated returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


