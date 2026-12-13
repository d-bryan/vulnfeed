# CveBatch

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cves** | [**[]CveDetail**](CveDetail.md) | The known CVEs, in the order their IDs were first given. Unknown IDs are left out. | 

## Methods

### NewCveBatch

`func NewCveBatch(cves []CveDetail, ) *CveBatch`

NewCveBatch instantiates a new CveBatch object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveBatchWithDefaults

`func NewCveBatchWithDefaults() *CveBatch`

NewCveBatchWithDefaults instantiates a new CveBatch object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCves

`func (o *CveBatch) GetCves() []CveDetail`

GetCves returns the Cves field if non-nil, zero value otherwise.

### GetCvesOk

`func (o *CveBatch) GetCvesOk() (*[]CveDetail, bool)`

GetCvesOk returns a tuple with the Cves field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCves

`func (o *CveBatch) SetCves(v []CveDetail)`

SetCves sets Cves field to given value.


### SetCvesNil

`func (o *CveBatch) SetCvesNil(b bool)`

 SetCvesNil sets the value for Cves to be an explicit nil

### UnsetCves
`func (o *CveBatch) UnsetCves()`

UnsetCves ensures that no value is present for Cves, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


