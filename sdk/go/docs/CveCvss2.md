# CveCvss2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessComplexity** | Pointer to **string** |  | [optional] 
**AccessVector** | Pointer to **string** |  | [optional] 
**Authentication** | Pointer to **string** |  | [optional] 
**AvailabilityImpact** | Pointer to **string** |  | [optional] 
**BaseScore** | **float64** | CVSS v2 base score. | 
**ConfidentialityImpact** | Pointer to **string** |  | [optional] 
**ExploitabilityScore** | Pointer to **float64** | Where the feed gives it. | [optional] 
**ImpactScore** | Pointer to **float64** | Where the feed gives it. | [optional] 
**IntegrityImpact** | Pointer to **string** |  | [optional] 
**ObtainAllPrivilege** | Pointer to **bool** | Where the feed gives it. | [optional] 
**ObtainOtherPrivilege** | Pointer to **bool** | Where the feed gives it. | [optional] 
**ObtainUserPrivilege** | Pointer to **bool** | Where the feed gives it. | [optional] 
**Severity** | Pointer to **string** |  | [optional] 
**Source** | Pointer to **string** | Who made the assessment, where the feed says. | [optional] 
**Type** | Pointer to **string** | Primary or Secondary, where the feed says. | [optional] 
**UserInteractionRequired** | Pointer to **bool** | Where the feed gives it. | [optional] 
**VectorString** | **string** | CVSS v2 vector string. | 

## Methods

### NewCveCvss2

`func NewCveCvss2(baseScore float64, vectorString string, ) *CveCvss2`

NewCveCvss2 instantiates a new CveCvss2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCveCvss2WithDefaults

`func NewCveCvss2WithDefaults() *CveCvss2`

NewCveCvss2WithDefaults instantiates a new CveCvss2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessComplexity

`func (o *CveCvss2) GetAccessComplexity() string`

GetAccessComplexity returns the AccessComplexity field if non-nil, zero value otherwise.

### GetAccessComplexityOk

`func (o *CveCvss2) GetAccessComplexityOk() (*string, bool)`

GetAccessComplexityOk returns a tuple with the AccessComplexity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessComplexity

`func (o *CveCvss2) SetAccessComplexity(v string)`

SetAccessComplexity sets AccessComplexity field to given value.

### HasAccessComplexity

`func (o *CveCvss2) HasAccessComplexity() bool`

HasAccessComplexity returns a boolean if a field has been set.

### GetAccessVector

`func (o *CveCvss2) GetAccessVector() string`

GetAccessVector returns the AccessVector field if non-nil, zero value otherwise.

### GetAccessVectorOk

`func (o *CveCvss2) GetAccessVectorOk() (*string, bool)`

GetAccessVectorOk returns a tuple with the AccessVector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessVector

`func (o *CveCvss2) SetAccessVector(v string)`

SetAccessVector sets AccessVector field to given value.

### HasAccessVector

`func (o *CveCvss2) HasAccessVector() bool`

HasAccessVector returns a boolean if a field has been set.

### GetAuthentication

`func (o *CveCvss2) GetAuthentication() string`

GetAuthentication returns the Authentication field if non-nil, zero value otherwise.

### GetAuthenticationOk

`func (o *CveCvss2) GetAuthenticationOk() (*string, bool)`

GetAuthenticationOk returns a tuple with the Authentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthentication

`func (o *CveCvss2) SetAuthentication(v string)`

SetAuthentication sets Authentication field to given value.

### HasAuthentication

`func (o *CveCvss2) HasAuthentication() bool`

HasAuthentication returns a boolean if a field has been set.

### GetAvailabilityImpact

`func (o *CveCvss2) GetAvailabilityImpact() string`

GetAvailabilityImpact returns the AvailabilityImpact field if non-nil, zero value otherwise.

### GetAvailabilityImpactOk

`func (o *CveCvss2) GetAvailabilityImpactOk() (*string, bool)`

GetAvailabilityImpactOk returns a tuple with the AvailabilityImpact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailabilityImpact

`func (o *CveCvss2) SetAvailabilityImpact(v string)`

SetAvailabilityImpact sets AvailabilityImpact field to given value.

### HasAvailabilityImpact

`func (o *CveCvss2) HasAvailabilityImpact() bool`

HasAvailabilityImpact returns a boolean if a field has been set.

### GetBaseScore

`func (o *CveCvss2) GetBaseScore() float64`

GetBaseScore returns the BaseScore field if non-nil, zero value otherwise.

### GetBaseScoreOk

`func (o *CveCvss2) GetBaseScoreOk() (*float64, bool)`

GetBaseScoreOk returns a tuple with the BaseScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseScore

`func (o *CveCvss2) SetBaseScore(v float64)`

SetBaseScore sets BaseScore field to given value.


### GetConfidentialityImpact

`func (o *CveCvss2) GetConfidentialityImpact() string`

GetConfidentialityImpact returns the ConfidentialityImpact field if non-nil, zero value otherwise.

### GetConfidentialityImpactOk

`func (o *CveCvss2) GetConfidentialityImpactOk() (*string, bool)`

GetConfidentialityImpactOk returns a tuple with the ConfidentialityImpact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidentialityImpact

`func (o *CveCvss2) SetConfidentialityImpact(v string)`

SetConfidentialityImpact sets ConfidentialityImpact field to given value.

### HasConfidentialityImpact

`func (o *CveCvss2) HasConfidentialityImpact() bool`

HasConfidentialityImpact returns a boolean if a field has been set.

### GetExploitabilityScore

`func (o *CveCvss2) GetExploitabilityScore() float64`

GetExploitabilityScore returns the ExploitabilityScore field if non-nil, zero value otherwise.

### GetExploitabilityScoreOk

`func (o *CveCvss2) GetExploitabilityScoreOk() (*float64, bool)`

GetExploitabilityScoreOk returns a tuple with the ExploitabilityScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExploitabilityScore

`func (o *CveCvss2) SetExploitabilityScore(v float64)`

SetExploitabilityScore sets ExploitabilityScore field to given value.

### HasExploitabilityScore

`func (o *CveCvss2) HasExploitabilityScore() bool`

HasExploitabilityScore returns a boolean if a field has been set.

### GetImpactScore

`func (o *CveCvss2) GetImpactScore() float64`

GetImpactScore returns the ImpactScore field if non-nil, zero value otherwise.

### GetImpactScoreOk

`func (o *CveCvss2) GetImpactScoreOk() (*float64, bool)`

GetImpactScoreOk returns a tuple with the ImpactScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactScore

`func (o *CveCvss2) SetImpactScore(v float64)`

SetImpactScore sets ImpactScore field to given value.

### HasImpactScore

`func (o *CveCvss2) HasImpactScore() bool`

HasImpactScore returns a boolean if a field has been set.

### GetIntegrityImpact

`func (o *CveCvss2) GetIntegrityImpact() string`

GetIntegrityImpact returns the IntegrityImpact field if non-nil, zero value otherwise.

### GetIntegrityImpactOk

`func (o *CveCvss2) GetIntegrityImpactOk() (*string, bool)`

GetIntegrityImpactOk returns a tuple with the IntegrityImpact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrityImpact

`func (o *CveCvss2) SetIntegrityImpact(v string)`

SetIntegrityImpact sets IntegrityImpact field to given value.

### HasIntegrityImpact

`func (o *CveCvss2) HasIntegrityImpact() bool`

HasIntegrityImpact returns a boolean if a field has been set.

### GetObtainAllPrivilege

`func (o *CveCvss2) GetObtainAllPrivilege() bool`

GetObtainAllPrivilege returns the ObtainAllPrivilege field if non-nil, zero value otherwise.

### GetObtainAllPrivilegeOk

`func (o *CveCvss2) GetObtainAllPrivilegeOk() (*bool, bool)`

GetObtainAllPrivilegeOk returns a tuple with the ObtainAllPrivilege field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObtainAllPrivilege

`func (o *CveCvss2) SetObtainAllPrivilege(v bool)`

SetObtainAllPrivilege sets ObtainAllPrivilege field to given value.

### HasObtainAllPrivilege

`func (o *CveCvss2) HasObtainAllPrivilege() bool`

HasObtainAllPrivilege returns a boolean if a field has been set.

### GetObtainOtherPrivilege

`func (o *CveCvss2) GetObtainOtherPrivilege() bool`

GetObtainOtherPrivilege returns the ObtainOtherPrivilege field if non-nil, zero value otherwise.

### GetObtainOtherPrivilegeOk

`func (o *CveCvss2) GetObtainOtherPrivilegeOk() (*bool, bool)`

GetObtainOtherPrivilegeOk returns a tuple with the ObtainOtherPrivilege field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObtainOtherPrivilege

`func (o *CveCvss2) SetObtainOtherPrivilege(v bool)`

SetObtainOtherPrivilege sets ObtainOtherPrivilege field to given value.

### HasObtainOtherPrivilege

`func (o *CveCvss2) HasObtainOtherPrivilege() bool`

HasObtainOtherPrivilege returns a boolean if a field has been set.

### GetObtainUserPrivilege

`func (o *CveCvss2) GetObtainUserPrivilege() bool`

GetObtainUserPrivilege returns the ObtainUserPrivilege field if non-nil, zero value otherwise.

### GetObtainUserPrivilegeOk

`func (o *CveCvss2) GetObtainUserPrivilegeOk() (*bool, bool)`

GetObtainUserPrivilegeOk returns a tuple with the ObtainUserPrivilege field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObtainUserPrivilege

`func (o *CveCvss2) SetObtainUserPrivilege(v bool)`

SetObtainUserPrivilege sets ObtainUserPrivilege field to given value.

### HasObtainUserPrivilege

`func (o *CveCvss2) HasObtainUserPrivilege() bool`

HasObtainUserPrivilege returns a boolean if a field has been set.

### GetSeverity

`func (o *CveCvss2) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *CveCvss2) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *CveCvss2) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *CveCvss2) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### GetSource

`func (o *CveCvss2) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *CveCvss2) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *CveCvss2) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *CveCvss2) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetType

`func (o *CveCvss2) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CveCvss2) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CveCvss2) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CveCvss2) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUserInteractionRequired

`func (o *CveCvss2) GetUserInteractionRequired() bool`

GetUserInteractionRequired returns the UserInteractionRequired field if non-nil, zero value otherwise.

### GetUserInteractionRequiredOk

`func (o *CveCvss2) GetUserInteractionRequiredOk() (*bool, bool)`

GetUserInteractionRequiredOk returns a tuple with the UserInteractionRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserInteractionRequired

`func (o *CveCvss2) SetUserInteractionRequired(v bool)`

SetUserInteractionRequired sets UserInteractionRequired field to given value.

### HasUserInteractionRequired

`func (o *CveCvss2) HasUserInteractionRequired() bool`

HasUserInteractionRequired returns a boolean if a field has been set.

### GetVectorString

`func (o *CveCvss2) GetVectorString() string`

GetVectorString returns the VectorString field if non-nil, zero value otherwise.

### GetVectorStringOk

`func (o *CveCvss2) GetVectorStringOk() (*string, bool)`

GetVectorStringOk returns a tuple with the VectorString field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorString

`func (o *CveCvss2) SetVectorString(v string)`

SetVectorString sets VectorString field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


