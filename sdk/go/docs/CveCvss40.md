# CveCvss40

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BaseScore** | **float64** | CVSS v4.0 base score. | 
**BaseSeverity** | Pointer to **string** |  | [optional] 
**EnvironmentalScore** | Pointer to **float64** |  | [optional] 
**EnvironmentalSeverity** | Pointer to **string** |  | [optional] 
**Source** | Pointer to **string** | Who made the assessment, where the feed says. | [optional] 
**ThreatScore** | Pointer to **float64** |  | [optional] 
**ThreatSeverity** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** | Primary or Secondary, where the feed says. | [optional] 
**VectorString** | **string** | CVSS v4.0 vector string. | 

## Methods

### NewCveCvss40

`func NewCveCvss40(baseScore float64, vectorString string, ) *CveCvss40`

NewCveCvss40 instantiates a new CveCvss40 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveCvss40WithDefaults

`func NewCveCvss40WithDefaults() *CveCvss40`

NewCveCvss40WithDefaults instantiates a new CveCvss40 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBaseScore

`func (o *CveCvss40) GetBaseScore() float64`

GetBaseScore returns the BaseScore field if non-nil, zero value otherwise.

### GetBaseScoreOk

`func (o *CveCvss40) GetBaseScoreOk() (*float64, bool)`

GetBaseScoreOk returns a tuple with the BaseScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseScore

`func (o *CveCvss40) SetBaseScore(v float64)`

SetBaseScore sets BaseScore field to given value.


### GetBaseSeverity

`func (o *CveCvss40) GetBaseSeverity() string`

GetBaseSeverity returns the BaseSeverity field if non-nil, zero value otherwise.

### GetBaseSeverityOk

`func (o *CveCvss40) GetBaseSeverityOk() (*string, bool)`

GetBaseSeverityOk returns a tuple with the BaseSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseSeverity

`func (o *CveCvss40) SetBaseSeverity(v string)`

SetBaseSeverity sets BaseSeverity field to given value.

### HasBaseSeverity

`func (o *CveCvss40) HasBaseSeverity() bool`

HasBaseSeverity returns a boolean if a field has been set.

### GetEnvironmentalScore

`func (o *CveCvss40) GetEnvironmentalScore() float64`

GetEnvironmentalScore returns the EnvironmentalScore field if non-nil, zero value otherwise.

### GetEnvironmentalScoreOk

`func (o *CveCvss40) GetEnvironmentalScoreOk() (*float64, bool)`

GetEnvironmentalScoreOk returns a tuple with the EnvironmentalScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironmentalScore

`func (o *CveCvss40) SetEnvironmentalScore(v float64)`

SetEnvironmentalScore sets EnvironmentalScore field to given value.

### HasEnvironmentalScore

`func (o *CveCvss40) HasEnvironmentalScore() bool`

HasEnvironmentalScore returns a boolean if a field has been set.

### GetEnvironmentalSeverity

`func (o *CveCvss40) GetEnvironmentalSeverity() string`

GetEnvironmentalSeverity returns the EnvironmentalSeverity field if non-nil, zero value otherwise.

### GetEnvironmentalSeverityOk

`func (o *CveCvss40) GetEnvironmentalSeverityOk() (*string, bool)`

GetEnvironmentalSeverityOk returns a tuple with the EnvironmentalSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironmentalSeverity

`func (o *CveCvss40) SetEnvironmentalSeverity(v string)`

SetEnvironmentalSeverity sets EnvironmentalSeverity field to given value.

### HasEnvironmentalSeverity

`func (o *CveCvss40) HasEnvironmentalSeverity() bool`

HasEnvironmentalSeverity returns a boolean if a field has been set.

### GetSource

`func (o *CveCvss40) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *CveCvss40) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *CveCvss40) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *CveCvss40) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetThreatScore

`func (o *CveCvss40) GetThreatScore() float64`

GetThreatScore returns the ThreatScore field if non-nil, zero value otherwise.

### GetThreatScoreOk

`func (o *CveCvss40) GetThreatScoreOk() (*float64, bool)`

GetThreatScoreOk returns a tuple with the ThreatScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreatScore

`func (o *CveCvss40) SetThreatScore(v float64)`

SetThreatScore sets ThreatScore field to given value.

### HasThreatScore

`func (o *CveCvss40) HasThreatScore() bool`

HasThreatScore returns a boolean if a field has been set.

### GetThreatSeverity

`func (o *CveCvss40) GetThreatSeverity() string`

GetThreatSeverity returns the ThreatSeverity field if non-nil, zero value otherwise.

### GetThreatSeverityOk

`func (o *CveCvss40) GetThreatSeverityOk() (*string, bool)`

GetThreatSeverityOk returns a tuple with the ThreatSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreatSeverity

`func (o *CveCvss40) SetThreatSeverity(v string)`

SetThreatSeverity sets ThreatSeverity field to given value.

### HasThreatSeverity

`func (o *CveCvss40) HasThreatSeverity() bool`

HasThreatSeverity returns a boolean if a field has been set.

### GetType

`func (o *CveCvss40) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CveCvss40) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CveCvss40) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CveCvss40) HasType() bool`

HasType returns a boolean if a field has been set.

### GetVectorString

`func (o *CveCvss40) GetVectorString() string`

GetVectorString returns the VectorString field if non-nil, zero value otherwise.

### GetVectorStringOk

`func (o *CveCvss40) GetVectorStringOk() (*string, bool)`

GetVectorStringOk returns a tuple with the VectorString field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorString

`func (o *CveCvss40) SetVectorString(v string)`

SetVectorString sets VectorString field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


