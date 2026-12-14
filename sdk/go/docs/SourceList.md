# SourceList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | [**[]SourceStatus**](SourceStatus.md) | One entry per configured item of every known source. | 

## Methods

### NewSourceList

`func NewSourceList(items []SourceStatus, ) *SourceList`

NewSourceList instantiates a new SourceList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSourceListWithDefaults

`func NewSourceListWithDefaults() *SourceList`

NewSourceListWithDefaults instantiates a new SourceList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *SourceList) GetItems() []SourceStatus`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *SourceList) GetItemsOk() (*[]SourceStatus, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *SourceList) SetItems(v []SourceStatus)`

SetItems sets Items field to given value.


### SetItemsNil

`func (o *SourceList) SetItemsNil(b bool)`

 SetItemsNil sets the value for Items to be an explicit nil

### UnsetItems
`func (o *SourceList) UnsetItems()`

UnsetItems ensures that no value is present for Items, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


