# OvalReference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RefId** | Pointer to **string** | The ID at that source. | [optional] 
**RefUrl** | Pointer to **string** | A link for the reference. | [optional] 
**Source** | Pointer to **string** | The reference&#39;s source, such as CVE, RHSA or USN. | [optional] 

## Methods

### NewOvalReference

`func NewOvalReference() *OvalReference`

NewOvalReference instantiates a new OvalReference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalReferenceWithDefaults

`func NewOvalReferenceWithDefaults() *OvalReference`

NewOvalReferenceWithDefaults instantiates a new OvalReference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRefId

`func (o *OvalReference) GetRefId() string`

GetRefId returns the RefId field if non-nil, zero value otherwise.

### GetRefIdOk

`func (o *OvalReference) GetRefIdOk() (*string, bool)`

GetRefIdOk returns a tuple with the RefId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefId

`func (o *OvalReference) SetRefId(v string)`

SetRefId sets RefId field to given value.

### HasRefId

`func (o *OvalReference) HasRefId() bool`

HasRefId returns a boolean if a field has been set.

### GetRefUrl

`func (o *OvalReference) GetRefUrl() string`

GetRefUrl returns the RefUrl field if non-nil, zero value otherwise.

### GetRefUrlOk

`func (o *OvalReference) GetRefUrlOk() (*string, bool)`

GetRefUrlOk returns a tuple with the RefUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefUrl

`func (o *OvalReference) SetRefUrl(v string)`

SetRefUrl sets RefUrl field to given value.

### HasRefUrl

`func (o *OvalReference) HasRefUrl() bool`

HasRefUrl returns a boolean if a field has been set.

### GetSource

`func (o *OvalReference) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *OvalReference) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *OvalReference) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *OvalReference) HasSource() bool`

HasSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


