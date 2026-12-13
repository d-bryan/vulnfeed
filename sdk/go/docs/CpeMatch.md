# CpeMatch

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Deprecated** | **bool** | Whether the feed that lists this CPE marks it deprecated. | 
**FormattedString** | **string** | CPE 2.3 formatted string (cpe:2.3:...). | 
**Score** | **float32** | Jaro similarity of title to the query, above 0 and at most 1. | 
**Title** | **string** | The CPE&#39;s title, which the search compared. | 
**Uri** | **string** | CPE 2.2 URI binding (cpe:/...). | 

## Methods

### NewCpeMatch

`func NewCpeMatch(deprecated bool, formattedString string, score float32, title string, uri string, ) *CpeMatch`

NewCpeMatch instantiates a new CpeMatch object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCpeMatchWithDefaults

`func NewCpeMatchWithDefaults() *CpeMatch`

NewCpeMatchWithDefaults instantiates a new CpeMatch object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeprecated

`func (o *CpeMatch) GetDeprecated() bool`

GetDeprecated returns the Deprecated field if non-nil, zero value otherwise.

### GetDeprecatedOk

`func (o *CpeMatch) GetDeprecatedOk() (*bool, bool)`

GetDeprecatedOk returns a tuple with the Deprecated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeprecated

`func (o *CpeMatch) SetDeprecated(v bool)`

SetDeprecated sets Deprecated field to given value.


### GetFormattedString

`func (o *CpeMatch) GetFormattedString() string`

GetFormattedString returns the FormattedString field if non-nil, zero value otherwise.

### GetFormattedStringOk

`func (o *CpeMatch) GetFormattedStringOk() (*string, bool)`

GetFormattedStringOk returns a tuple with the FormattedString field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormattedString

`func (o *CpeMatch) SetFormattedString(v string)`

SetFormattedString sets FormattedString field to given value.


### GetScore

`func (o *CpeMatch) GetScore() float32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *CpeMatch) GetScoreOk() (*float32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *CpeMatch) SetScore(v float32)`

SetScore sets Score field to given value.


### GetTitle

`func (o *CpeMatch) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CpeMatch) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CpeMatch) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetUri

`func (o *CpeMatch) GetUri() string`

GetUri returns the Uri field if non-nil, zero value otherwise.

### GetUriOk

`func (o *CpeMatch) GetUriOk() (*string, bool)`

GetUriOk returns a tuple with the Uri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUri

`func (o *CpeMatch) SetUri(v string)`

SetUri sets Uri field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


