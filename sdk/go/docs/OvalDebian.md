# OvalDebian

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | The DSA&#39;s date, in RFC 3339; absent when the feed gives none. | [optional] 
**Dsa** | Pointer to **string** | The Debian Security Advisory, such as DSA-6182. | [optional] 
**MoreInfo** | Pointer to **string** | Debian&#39;s further information. | [optional] 

## Methods

### NewOvalDebian

`func NewOvalDebian() *OvalDebian`

NewOvalDebian instantiates a new OvalDebian object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalDebianWithDefaults

`func NewOvalDebianWithDefaults() *OvalDebian`

NewOvalDebianWithDefaults instantiates a new OvalDebian object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *OvalDebian) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *OvalDebian) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *OvalDebian) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *OvalDebian) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetDsa

`func (o *OvalDebian) GetDsa() string`

GetDsa returns the Dsa field if non-nil, zero value otherwise.

### GetDsaOk

`func (o *OvalDebian) GetDsaOk() (*string, bool)`

GetDsaOk returns a tuple with the Dsa field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDsa

`func (o *OvalDebian) SetDsa(v string)`

SetDsa sets Dsa field to given value.

### HasDsa

`func (o *OvalDebian) HasDsa() bool`

HasDsa returns a boolean if a field has been set.

### GetMoreInfo

`func (o *OvalDebian) GetMoreInfo() string`

GetMoreInfo returns the MoreInfo field if non-nil, zero value otherwise.

### GetMoreInfoOk

`func (o *OvalDebian) GetMoreInfoOk() (*string, bool)`

GetMoreInfoOk returns a tuple with the MoreInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMoreInfo

`func (o *OvalDebian) SetMoreInfo(v string)`

SetMoreInfo sets MoreInfo field to given value.

### HasMoreInfo

`func (o *OvalDebian) HasMoreInfo() bool`

HasMoreInfo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


