# OvalAdvisoryCves

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdvisoryId** | **string** | The advisory&#39;s ID, such as DSA-6182, USN-8174-1 or RHSA-2022:1728. | 
**CveIds** | **[]string** | The CVEs it fixes, each once, in numeric order (year, then number). | 

## Methods

### NewOvalAdvisoryCves

`func NewOvalAdvisoryCves(advisoryId string, cveIds []string, ) *OvalAdvisoryCves`

NewOvalAdvisoryCves instantiates a new OvalAdvisoryCves object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalAdvisoryCvesWithDefaults

`func NewOvalAdvisoryCvesWithDefaults() *OvalAdvisoryCves`

NewOvalAdvisoryCvesWithDefaults instantiates a new OvalAdvisoryCves object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvisoryId

`func (o *OvalAdvisoryCves) GetAdvisoryId() string`

GetAdvisoryId returns the AdvisoryId field if non-nil, zero value otherwise.

### GetAdvisoryIdOk

`func (o *OvalAdvisoryCves) GetAdvisoryIdOk() (*string, bool)`

GetAdvisoryIdOk returns a tuple with the AdvisoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvisoryId

`func (o *OvalAdvisoryCves) SetAdvisoryId(v string)`

SetAdvisoryId sets AdvisoryId field to given value.


### GetCveIds

`func (o *OvalAdvisoryCves) GetCveIds() []string`

GetCveIds returns the CveIds field if non-nil, zero value otherwise.

### GetCveIdsOk

`func (o *OvalAdvisoryCves) GetCveIdsOk() (*[]string, bool)`

GetCveIdsOk returns a tuple with the CveIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveIds

`func (o *OvalAdvisoryCves) SetCveIds(v []string)`

SetCveIds sets CveIds field to given value.


### SetCveIdsNil

`func (o *OvalAdvisoryCves) SetCveIdsNil(b bool)`

 SetCveIdsNil sets the value for CveIds to be an explicit nil

### UnsetCveIds
`func (o *OvalAdvisoryCves) UnsetCveIds()`

UnsetCveIds ensures that no value is present for CveIds, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


