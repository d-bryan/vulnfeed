# OvalResolution

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Components** | **[]string** | The packages in that state. | 
**State** | Pointer to **string** | The resolution state, such as Affected or Will not fix. | [optional] 

## Methods

### NewOvalResolution

`func NewOvalResolution(components []string, ) *OvalResolution`

NewOvalResolution instantiates a new OvalResolution object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalResolutionWithDefaults

`func NewOvalResolutionWithDefaults() *OvalResolution`

NewOvalResolutionWithDefaults instantiates a new OvalResolution object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComponents

`func (o *OvalResolution) GetComponents() []string`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *OvalResolution) GetComponentsOk() (*[]string, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *OvalResolution) SetComponents(v []string)`

SetComponents sets Components field to given value.


### SetComponentsNil

`func (o *OvalResolution) SetComponentsNil(b bool)`

 SetComponentsNil sets the value for Components to be an explicit nil

### UnsetComponents
`func (o *OvalResolution) UnsetComponents()`

UnsetComponents ensures that no value is present for Components, not even an explicit nil
### GetState

`func (o *OvalResolution) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OvalResolution) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OvalResolution) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *OvalResolution) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


