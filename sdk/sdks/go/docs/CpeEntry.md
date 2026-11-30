# CpeEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Deprecated** | **bool** | Whether the feed that lists this CPE marks it deprecated. | 
**FormattedString** | **string** | CPE 2.3 formatted string (cpe:2.3:...). | 
**Uri** | **string** | CPE 2.2 URI binding (cpe:/...). listCveIds and listCvesByCpe take this form. | 

## Methods

### NewCpeEntry

`func NewCpeEntry(deprecated bool, formattedString string, uri string, ) *CpeEntry`

NewCpeEntry instantiates a new CpeEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCpeEntryWithDefaults

`func NewCpeEntryWithDefaults() *CpeEntry`

NewCpeEntryWithDefaults instantiates a new CpeEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeprecated

`func (o *CpeEntry) GetDeprecated() bool`

GetDeprecated returns the Deprecated field if non-nil, zero value otherwise.

### GetDeprecatedOk

`func (o *CpeEntry) GetDeprecatedOk() (*bool, bool)`

GetDeprecatedOk returns a tuple with the Deprecated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeprecated

`func (o *CpeEntry) SetDeprecated(v bool)`

SetDeprecated sets Deprecated field to given value.


### GetFormattedString

`func (o *CpeEntry) GetFormattedString() string`

GetFormattedString returns the FormattedString field if non-nil, zero value otherwise.

### GetFormattedStringOk

`func (o *CpeEntry) GetFormattedStringOk() (*string, bool)`

GetFormattedStringOk returns a tuple with the FormattedString field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormattedString

`func (o *CpeEntry) SetFormattedString(v string)`

SetFormattedString sets FormattedString field to given value.


### GetUri

`func (o *CpeEntry) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *CpeEntry) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *CpeEntry) SetUri(v string)`

SetUri sets Uri field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


