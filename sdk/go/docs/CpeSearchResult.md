# CpeSearchResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Matches** | [**[]CpeMatch**](CpeMatch.md) | Matches by score descending, then title, then uri. | 

## Methods

### NewCpeSearchResult

`func NewCpeSearchResult(matches []CpeMatch, ) *CpeSearchResult`

NewCpeSearchResult instantiates a new CpeSearchResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCpeSearchResultWithDefaults

`func NewCpeSearchResultWithDefaults() *CpeSearchResult`

NewCpeSearchResultWithDefaults instantiates a new CpeSearchResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMatches

`func (o *CpeSearchResult) GetMatches() []CpeMatch`

GetMatches returns the Matches field if non-nil, zero value otherwise.

### GetMatchesOk

`func (o *CpeSearchResult) GetMatchesOk() (*[]CpeMatch, bool)`

GetMatchesOk returns a tuple with the Matches field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatches

`func (o *CpeSearchResult) SetMatches(v []CpeMatch)`

SetMatches sets Matches field to given value.


### SetMatchesNil

`func (o *CpeSearchResult) SetMatchesNil(b bool)`

 SetMatchesNil sets the value for Matches to be an explicit nil

### UnsetMatches
`func (o *CpeSearchResult) UnsetMatches()`

UnsetMatches ensures that no value is present for Matches, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


