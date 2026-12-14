# PageAdvisoryCves

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | [**[]AdvisoryCves**](AdvisoryCves.md) | Items on this page, in sort-key order. | 
**NextCursor** | Pointer to **string** | Opaque cursor for the next page. Absent on the last page. | [optional] 

## Methods

### NewPageAdvisoryCves

`func NewPageAdvisoryCves(items []AdvisoryCves, ) *PageAdvisoryCves`

NewPageAdvisoryCves instantiates a new PageAdvisoryCves object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageAdvisoryCvesWithDefaults

`func NewPageAdvisoryCvesWithDefaults() *PageAdvisoryCves`

NewPageAdvisoryCvesWithDefaults instantiates a new PageAdvisoryCves object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *PageAdvisoryCves) GetItems() []AdvisoryCves`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *PageAdvisoryCves) GetItemsOk() (*[]AdvisoryCves, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *PageAdvisoryCves) SetItems(v []AdvisoryCves)`

SetItems sets Items field to given value.


### SetItemsNil

`func (o *PageAdvisoryCves) SetItemsNil(b bool)`

 SetItemsNil sets the value for Items to be an explicit nil

### UnsetItems
`func (o *PageAdvisoryCves) UnsetItems()`

UnsetItems ensures that no value is present for Items, not even an explicit nil
### GetNextCursor

`func (o *PageAdvisoryCves) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *PageAdvisoryCves) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *PageAdvisoryCves) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.

### HasNextCursor

`func (o *PageAdvisoryCves) HasNextCursor() bool`

HasNextCursor returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


