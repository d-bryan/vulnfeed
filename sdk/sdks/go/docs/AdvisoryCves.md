# AdvisoryCves

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AdvisoryId** | **string** | The advisory&#39;s ID, as its feed writes it. | 
**CveIds** | **[]string** | The CVE IDs the advisory covers, each once, in numeric order. An advisory that names no CVE is not listed. | 

## Methods

### NewAdvisoryCves

`func NewAdvisoryCves(advisoryId string, cveIds []string, ) *AdvisoryCves`

NewAdvisoryCves instantiates a new AdvisoryCves object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdvisoryCvesWithDefaults

`func NewAdvisoryCvesWithDefaults() *AdvisoryCves`

NewAdvisoryCvesWithDefaults instantiates a new AdvisoryCves object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvisoryId

`func (o *AdvisoryCves) GetAdvisoryId() string`

GetAdvisoryId returns the AdvisoryId field if non-nil, zero value otherwise.

### GetAdvisoryIdOk

`func (o *AdvisoryCves) GetAdvisoryIdOk() (*string, bool)`

GetAdvisoryIdOk returns a tuple with the AdvisoryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvisoryId

`func (o *AdvisoryCves) SetAdvisoryId(v string)`

SetAdvisoryId sets AdvisoryId field to given value.


### GetCveIds

`func (o *AdvisoryCves) GetCveIds() []string`

GetCveIds returns the CveIds field if non-nil, zero value otherwise.

### GetCveIdsOk

`func (o *AdvisoryCves) GetCveIdsOk() (*[]string, bool)`

GetCveIdsOk returns a tuple with the CveIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveIds

`func (o *AdvisoryCves) SetCveIds(v []string)`

SetCveIds sets CveIds field to given value.


### SetCveIdsNil

`func (o *AdvisoryCves) SetCveIdsNil(b bool)`

 SetCveIdsNil sets the value for CveIds to be an explicit nil

### UnsetCveIds
`func (o *AdvisoryCves) UnsetCveIds()`

UnsetCveIds ensures that no value is present for CveIds, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


