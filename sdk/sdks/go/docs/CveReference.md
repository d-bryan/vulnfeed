# CveReference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Link** | **string** | The URL. | 
**Name** | Pointer to **string** |  | [optional] 
**Source** | Pointer to **string** |  | [optional] 
**Tags** | Pointer to **string** | The feed&#39;s tags, as one string. | [optional] 

## Methods

### NewCveReference

`func NewCveReference(link string, ) *CveReference`

NewCveReference instantiates a new CveReference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveReferenceWithDefaults

`func NewCveReferenceWithDefaults() *CveReference`

NewCveReferenceWithDefaults instantiates a new CveReference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLink

`func (o *CveReference) GetLink() string`

GetLink returns the Link field if non-nil, zero value otherwise.

### GetLinkOk

`func (o *CveReference) GetLinkOk() (*string, bool)`

GetLinkOk returns a tuple with the Link field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLink

`func (o *CveReference) SetLink(v string)`

SetLink sets Link field to given value.


### GetName

`func (o *CveReference) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CveReference) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CveReference) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CveReference) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSource

`func (o *CveReference) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *CveReference) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *CveReference) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *CveReference) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetTags

`func (o *CveReference) GetTags() string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CveReference) GetTagsOk() (*string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CveReference) SetTags(v string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CveReference) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


