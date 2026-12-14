# CveCwe

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CweId** | **string** | CWE ID, such as CWE-79. | 
**Source** | Pointer to **string** | Who assigned it, where the feed says. | [optional] 
**Type** | Pointer to **string** | Primary or Secondary, where the feed says. | [optional] 

## Methods

### NewCveCwe

`func NewCveCwe(cweId string, ) *CveCwe`

NewCveCwe instantiates a new CveCwe object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveCweWithDefaults

`func NewCveCweWithDefaults() *CveCwe`

NewCveCweWithDefaults instantiates a new CveCwe object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCweId

`func (o *CveCwe) GetCweId() string`

GetCweId returns the CweId field if non-nil, zero value otherwise.

### GetCweIdOk

`func (o *CveCwe) GetCweIdOk() (*string, bool)`

GetCweIdOk returns a tuple with the CweId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCweId

`func (o *CveCwe) SetCweId(v string)`

SetCweId sets CweId field to given value.


### GetSource

`func (o *CveCwe) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *CveCwe) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *CveCwe) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *CveCwe) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetType

`func (o *CveCwe) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CveCwe) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CveCwe) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CveCwe) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


