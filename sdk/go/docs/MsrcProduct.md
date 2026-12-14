# MsrcProduct

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Impact** | Pointer to **string** | The impact on this product, such as Remote Code Execution. | [optional] 
**Kbs** | [**[]MsrcKb**](MsrcKb.md) | The updates that fix the vulnerability for this product. | 
**Name** | **string** | The product&#39;s name. | 
**ProductId** | Pointer to **string** | Microsoft&#39;s product ID. | [optional] 
**ScoreSet** | Pointer to [**MsrcScoreSet**](MsrcScoreSet.md) |  | [optional] 
**Severity** | Pointer to **string** | The severity for this product, such as Critical. | [optional] 

## Methods

### NewMsrcProduct

`func NewMsrcProduct(kbs []MsrcKb, name string, ) *MsrcProduct`

NewMsrcProduct instantiates a new MsrcProduct object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMsrcProductWithDefaults

`func NewMsrcProductWithDefaults() *MsrcProduct`

NewMsrcProductWithDefaults instantiates a new MsrcProduct object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImpact

`func (o *MsrcProduct) GetImpact() string`

GetImpact returns the Impact field if non-nil, zero value otherwise.

### GetImpactOk

`func (o *MsrcProduct) GetImpactOk() (*string, bool)`

GetImpactOk returns a tuple with the Impact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpact

`func (o *MsrcProduct) SetImpact(v string)`

SetImpact sets Impact field to given value.

### HasImpact

`func (o *MsrcProduct) HasImpact() bool`

HasImpact returns a boolean if a field has been set.

### GetKbs

`func (o *MsrcProduct) GetKbs() []MsrcKb`

GetKbs returns the Kbs field if non-nil, zero value otherwise.

### GetKbsOk

`func (o *MsrcProduct) GetKbsOk() (*[]MsrcKb, bool)`

GetKbsOk returns a tuple with the Kbs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKbs

`func (o *MsrcProduct) SetKbs(v []MsrcKb)`

SetKbs sets Kbs field to given value.


### SetKbsNil

`func (o *MsrcProduct) SetKbsNil(b bool)`

 SetKbsNil sets the value for Kbs to be an explicit nil

### UnsetKbs
`func (o *MsrcProduct) UnsetKbs()`

UnsetKbs ensures that no value is present for Kbs, not even an explicit nil
### GetName

`func (o *MsrcProduct) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MsrcProduct) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MsrcProduct) SetName(v string)`

SetName sets Name field to given value.


### GetProductId

`func (o *MsrcProduct) GetProductId() string`

GetProductId returns the ProductId field if non-nil, zero value otherwise.

### GetProductIdOk

`func (o *MsrcProduct) GetProductIdOk() (*string, bool)`

GetProductIdOk returns a tuple with the ProductId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductId

`func (o *MsrcProduct) SetProductId(v string)`

SetProductId sets ProductId field to given value.

### HasProductId

`func (o *MsrcProduct) HasProductId() bool`

HasProductId returns a boolean if a field has been set.

### GetScoreSet

`func (o *MsrcProduct) GetScoreSet() MsrcScoreSet`

GetScoreSet returns the ScoreSet field if non-nil, zero value otherwise.

### GetScoreSetOk

`func (o *MsrcProduct) GetScoreSetOk() (*MsrcScoreSet, bool)`

GetScoreSetOk returns a tuple with the ScoreSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScoreSet

`func (o *MsrcProduct) SetScoreSet(v MsrcScoreSet)`

SetScoreSet sets ScoreSet field to given value.

### HasScoreSet

`func (o *MsrcProduct) HasScoreSet() bool`

HasScoreSet returns a boolean if a field has been set.

### GetSeverity

`func (o *MsrcProduct) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *MsrcProduct) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *MsrcProduct) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *MsrcProduct) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


