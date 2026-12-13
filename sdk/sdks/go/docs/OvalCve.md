# OvalCve

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CveId** | **string** | The CVE ID. | 
**Cvss2** | Pointer to **string** | CVSS v2 score and vector as the feed gives them. | [optional] 
**Cvss3** | Pointer to **string** | CVSS v3 score and vector as the feed gives them. | [optional] 
**Cwe** | Pointer to **string** | CWE ID as the feed gives it. | [optional] 
**Href** | Pointer to **string** | A link for the CVE. | [optional] 
**Impact** | Pointer to **string** | Impact as the feed gives it. | [optional] 
**Public** | Pointer to **string** | When the CVE was made public, as the feed gives it. | [optional] 

## Methods

### NewOvalCve

`func NewOvalCve(cveId string, ) *OvalCve`

NewOvalCve instantiates a new OvalCve object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalCveWithDefaults

`func NewOvalCveWithDefaults() *OvalCve`

NewOvalCveWithDefaults instantiates a new OvalCve object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCveId

`func (o *OvalCve) GetCveId() string`

GetCveId returns the CveId field if non-nil, zero value otherwise.

### GetCveIdOk

`func (o *OvalCve) GetCveIdOk() (*string, bool)`

GetCveIdOk returns a tuple with the CveId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCveId

`func (o *OvalCve) SetCveId(v string)`

SetCveId sets CveId field to given value.


### GetCvss2

`func (o *OvalCve) GetCvss2() string`

GetCvss2 returns the Cvss2 field if non-nil, zero value otherwise.

### GetCvss2Ok

`func (o *OvalCve) GetCvss2Ok() (*string, bool)`

GetCvss2Ok returns a tuple with the Cvss2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss2

`func (o *OvalCve) SetCvss2(v string)`

SetCvss2 sets Cvss2 field to given value.

### HasCvss2

`func (o *OvalCve) HasCvss2() bool`

HasCvss2 returns a boolean if a field has been set.

### GetCvss3

`func (o *OvalCve) GetCvss3() string`

GetCvss3 returns the Cvss3 field if non-nil, zero value otherwise.

### GetCvss3Ok

`func (o *OvalCve) GetCvss3Ok() (*string, bool)`

GetCvss3Ok returns a tuple with the Cvss3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvss3

`func (o *OvalCve) SetCvss3(v string)`

SetCvss3 sets Cvss3 field to given value.

### HasCvss3

`func (o *OvalCve) HasCvss3() bool`

HasCvss3 returns a boolean if a field has been set.

### GetCwe

`func (o *OvalCve) GetCwe() string`

GetCwe returns the Cwe field if non-nil, zero value otherwise.

### GetCweOk

`func (o *OvalCve) GetCweOk() (*string, bool)`

GetCweOk returns a tuple with the Cwe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCwe

`func (o *OvalCve) SetCwe(v string)`

SetCwe sets Cwe field to given value.

### HasCwe

`func (o *OvalCve) HasCwe() bool`

HasCwe returns a boolean if a field has been set.

### GetHref

`func (o *OvalCve) GetHref() string`

GetHref returns the Href field if non-nil, zero value otherwise.

### GetHrefOk

`func (o *OvalCve) GetHrefOk() (*string, bool)`

GetHrefOk returns a tuple with the Href field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHref

`func (o *OvalCve) SetHref(v string)`

SetHref sets Href field to given value.

### HasHref

`func (o *OvalCve) HasHref() bool`

HasHref returns a boolean if a field has been set.

### GetImpact

`func (o *OvalCve) GetImpact() string`

GetImpact returns the Impact field if non-nil, zero value otherwise.

### GetImpactOk

`func (o *OvalCve) GetImpactOk() (*string, bool)`

GetImpactOk returns a tuple with the Impact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpact

`func (o *OvalCve) SetImpact(v string)`

SetImpact sets Impact field to given value.

### HasImpact

`func (o *OvalCve) HasImpact() bool`

HasImpact returns a boolean if a field has been set.

### GetPublic

`func (o *OvalCve) GetPublic() string`

GetPublic returns the Public field if non-nil, zero value otherwise.

### GetPublicOk

`func (o *OvalCve) GetPublicOk() (*string, bool)`

GetPublicOk returns a tuple with the Public field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublic

`func (o *OvalCve) SetPublic(v string)`

SetPublic sets Public field to given value.

### HasPublic

`func (o *OvalCve) HasPublic() bool`

HasPublic returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


