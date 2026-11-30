# CveBatchRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CveIds** | **[]string** | 1 to 50 CVE IDs, in upper case: CVE-&lt;year&gt;-&lt;4 or more digits&gt;. A repeated ID is answered once. | 

## Methods

### NewCveBatchRequest

`func NewCveBatchRequest(cveIds []string, ) *CveBatchRequest`

NewCveBatchRequest instantiates a new CveBatchRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveBatchRequestWithDefaults

`func NewCveBatchRequestWithDefaults() *CveBatchRequest`

NewCveBatchRequestWithDefaults instantiates a new CveBatchRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCveIds

`func (o *CveBatchRequest) GetCveIds() []string`

GetCveIds returns the CveIds field if non-nil, zero value otherwise.

### GetCveIdsOk

`func (o *CveBatchRequest) GetCveIdsOk() (*[]string, bool)`

GetCveIdsOk returns a tuple with the CveIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveIds

`func (o *CveBatchRequest) SetCveIds(v []string)`

SetCveIds sets CveIds field to given value.


### SetCveIdsNil

`func (o *CveBatchRequest) SetCveIdsNil(b bool)`

 SetCveIdsNil sets the value for CveIds to be an explicit nil

### UnsetCveIds
`func (o *CveBatchRequest) UnsetCveIds()`

UnsetCveIds ensures that no value is present for CveIds, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


