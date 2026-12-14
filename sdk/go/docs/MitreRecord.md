# MitreRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssignerOrgId** | Pointer to **string** |  | [optional] 
**AssignerShortName** | Pointer to **string** |  | [optional] 
**Containers** | [**[]MitreContainer**](MitreContainer.md) | The CNA container and any ADP containers, such as CISA&#39;s. | 
**CveId** | **string** |  | 
**DatePublished** | Pointer to **time.Time** |  | [optional] 
**DateRejected** | Pointer to **time.Time** |  | [optional] 
**DateReserved** | Pointer to **time.Time** |  | [optional] 
**DateUpdated** | Pointer to **time.Time** |  | [optional] 
**State** | Pointer to **string** | PUBLISHED or REJECTED. | [optional] 

## Methods

### NewMitreRecord

`func NewMitreRecord(containers []MitreContainer, cveId string, ) *MitreRecord`

NewMitreRecord instantiates a new MitreRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMitreRecordWithDefaults

`func NewMitreRecordWithDefaults() *MitreRecord`

NewMitreRecordWithDefaults instantiates a new MitreRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignerOrgId

`func (o *MitreRecord) GetAssignerOrgId() string`

GetAssignerOrgId returns the AssignerOrgId field if non-nil, zero value otherwise.

### GetAssignerOrgIdOk

`func (o *MitreRecord) GetAssignerOrgIdOk() (*string, bool)`

GetAssignerOrgIdOk returns a tuple with the AssignerOrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignerOrgId

`func (o *MitreRecord) SetAssignerOrgId(v string)`

SetAssignerOrgId sets AssignerOrgId field to given value.

### HasAssignerOrgId

`func (o *MitreRecord) HasAssignerOrgId() bool`

HasAssignerOrgId returns a boolean if a field has been set.

### GetAssignerShortName

`func (o *MitreRecord) GetAssignerShortName() string`

GetAssignerShortName returns the AssignerShortName field if non-nil, zero value otherwise.

### GetAssignerShortNameOk

`func (o *MitreRecord) GetAssignerShortNameOk() (*string, bool)`

GetAssignerShortNameOk returns a tuple with the AssignerShortName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignerShortName

`func (o *MitreRecord) SetAssignerShortName(v string)`

SetAssignerShortName sets AssignerShortName field to given value.

### HasAssignerShortName

`func (o *MitreRecord) HasAssignerShortName() bool`

HasAssignerShortName returns a boolean if a field has been set.

### GetContainers

`func (o *MitreRecord) GetContainers() []MitreContainer`

GetContainers returns the Containers field if non-nil, zero value otherwise.

### GetContainersOk

`func (o *MitreRecord) GetContainersOk() (*[]MitreContainer, bool)`

GetContainersOk returns a tuple with the Containers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainers

`func (o *MitreRecord) SetContainers(v []MitreContainer)`

SetContainers sets Containers field to given value.


### SetContainersNil

`func (o *MitreRecord) SetContainersNil(b bool)`

 SetContainersNil sets the value for Containers to be an explicit nil

### UnsetContainers
`func (o *MitreRecord) UnsetContainers()`

UnsetContainers ensures that no value is present for Containers, not even an explicit nil
### GetCveId

`func (o *MitreRecord) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *MitreRecord) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *MitreRecord) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetDatePublished

`func (o *MitreRecord) GetDatePublished() time.Time`

GetDatePublished returns the DatePublished field if non-nil, zero value otherwise.

### GetDatePublishedOk

`func (o *MitreRecord) GetDatePublishedOk() (*time.Time, bool)`

GetDatePublishedOk returns a tuple with the DatePublished field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatePublished

`func (o *MitreRecord) SetDatePublished(v time.Time)`

SetDatePublished sets DatePublished field to given value.

### HasDatePublished

`func (o *MitreRecord) HasDatePublished() bool`

HasDatePublished returns a boolean if a field has been set.

### GetDateRejected

`func (o *MitreRecord) GetDateRejected() time.Time`

GetDateRejected returns the DateRejected field if non-nil, zero value otherwise.

### GetDateRejectedOk

`func (o *MitreRecord) GetDateRejectedOk() (*time.Time, bool)`

GetDateRejectedOk returns a tuple with the DateRejected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateRejected

`func (o *MitreRecord) SetDateRejected(v time.Time)`

SetDateRejected sets DateRejected field to given value.

### HasDateRejected

`func (o *MitreRecord) HasDateRejected() bool`

HasDateRejected returns a boolean if a field has been set.

### GetDateReserved

`func (o *MitreRecord) GetDateReserved() time.Time`

GetDateReserved returns the DateReserved field if non-nil, zero value otherwise.

### GetDateReservedOk

`func (o *MitreRecord) GetDateReservedOk() (*time.Time, bool)`

GetDateReservedOk returns a tuple with the DateReserved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateReserved

`func (o *MitreRecord) SetDateReserved(v time.Time)`

SetDateReserved sets DateReserved field to given value.

### HasDateReserved

`func (o *MitreRecord) HasDateReserved() bool`

HasDateReserved returns a boolean if a field has been set.

### GetDateUpdated

`func (o *MitreRecord) GetDateUpdated() time.Time`

GetDateUpdated returns the DateUpdated field if non-nil, zero value otherwise.

### GetDateUpdatedOk

`func (o *MitreRecord) GetDateUpdatedOk() (*time.Time, bool)`

GetDateUpdatedOk returns a tuple with the DateUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateUpdated

`func (o *MitreRecord) SetDateUpdated(v time.Time)`

SetDateUpdated sets DateUpdated field to given value.

### HasDateUpdated

`func (o *MitreRecord) HasDateUpdated() bool`

HasDateUpdated returns a boolean if a field has been set.

### GetState

`func (o *MitreRecord) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *MitreRecord) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *MitreRecord) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *MitreRecord) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


