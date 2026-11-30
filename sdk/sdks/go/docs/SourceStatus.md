# SourceStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | **bool** | Whether configuration enables the item. | 
**Feed** | Pointer to **string** | Feed, or OVAL family; absent where it does not apply. | [optional] 
**LastAttemptAt** | Pointer to **time.Time** | When the last load finished, successfully or not. | [optional] 
**LastError** | Pointer to **string** | The last load&#39;s error, when it failed. | [optional] 
**LastSuccessAt** | Pointer to **time.Time** | When the last successful load finished. | [optional] 
**Release** | Pointer to **string** | Release; absent where it does not apply. | [optional] 
**Source** | **string** | Source name, such as cve. | 
**Status** | **string** | Derived when read: disabled, never-loaded, unavailable (last load failed), stale (last success older than the stale threshold) or ok. | 
**UpstreamVersion** | Pointer to **string** | Upstream version of the data served: the data commit for msrc, the upstream library version for other sources. Absent when unknown. | [optional] 

## Methods

### NewSourceStatus

`func NewSourceStatus(enabled bool, source string, status string, ) *SourceStatus`

NewSourceStatus instantiates a new SourceStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSourceStatusWithDefaults

`func NewSourceStatusWithDefaults() *SourceStatus`

NewSourceStatusWithDefaults instantiates a new SourceStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *SourceStatus) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SourceStatus) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SourceStatus) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetFeed

`func (o *SourceStatus) GetFeed() string`

GetFeed returns the Feed field if non-nil, zero value otherwise.

### GetFeedOk

`func (o *SourceStatus) GetFeedOk() (*string, bool)`

GetFeedOk returns a tuple with the Feed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeed

`func (o *SourceStatus) SetFeed(v string)`

SetFeed sets Feed field to given value.

### HasFeed

`func (o *SourceStatus) HasFeed() bool`

HasFeed returns a boolean if a field has been set.

### GetLastAttemptAt

`func (o *SourceStatus) GetLastAttemptAt() time.Time`

GetLastAttemptAt returns the LastAttemptAt field if non-nil, zero value otherwise.

### GetLastAttemptAtOk

`func (o *SourceStatus) GetLastAttemptAtOk() (*time.Time, bool)`

GetLastAttemptAtOk returns a tuple with the LastAttemptAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastAttemptAt

`func (o *SourceStatus) SetLastAttemptAt(v time.Time)`

SetLastAttemptAt sets LastAttemptAt field to given value.

### HasLastAttemptAt

`func (o *SourceStatus) HasLastAttemptAt() bool`

HasLastAttemptAt returns a boolean if a field has been set.

### GetLastError

`func (o *SourceStatus) GetLastError() string`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *SourceStatus) GetLastErrorOk() (*string, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *SourceStatus) SetLastError(v string)`

SetLastError sets LastError field to given value.

### HasLastError

`func (o *SourceStatus) HasLastError() bool`

HasLastError returns a boolean if a field has been set.

### GetLastSuccessAt

`func (o *SourceStatus) GetLastSuccessAt() time.Time`

GetLastSuccessAt returns the LastSuccessAt field if non-nil, zero value otherwise.

### GetLastSuccessAtOk

`func (o *SourceStatus) GetLastSuccessAtOk() (*time.Time, bool)`

GetLastSuccessAtOk returns a tuple with the LastSuccessAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSuccessAt

`func (o *SourceStatus) SetLastSuccessAt(v time.Time)`

SetLastSuccessAt sets LastSuccessAt field to given value.

### HasLastSuccessAt

`func (o *SourceStatus) HasLastSuccessAt() bool`

HasLastSuccessAt returns a boolean if a field has been set.

### GetRelease

`func (o *SourceStatus) GetRelease() string`

GetRelease returns the Release field if non-nil, zero value otherwise.

### GetReleaseOk

`func (o *SourceStatus) GetReleaseOk() (*string, bool)`

GetReleaseOk returns a tuple with the Release field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelease

`func (o *SourceStatus) SetRelease(v string)`

SetRelease sets Release field to given value.

### HasRelease

`func (o *SourceStatus) HasRelease() bool`

HasRelease returns a boolean if a field has been set.

### GetSource

`func (o *SourceStatus) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *SourceStatus) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *SourceStatus) SetSource(v string)`

SetSource sets Source field to given value.


### GetStatus

`func (o *SourceStatus) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SourceStatus) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SourceStatus) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetUpstreamVersion

`func (o *SourceStatus) GetUpstreamVersion() string`

GetUpstreamVersion returns the UpstreamVersion field if non-nil, zero value otherwise.

### GetUpstreamVersionOk

`func (o *SourceStatus) GetUpstreamVersionOk() (*string, bool)`

GetUpstreamVersionOk returns a tuple with the UpstreamVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpstreamVersion

`func (o *SourceStatus) SetUpstreamVersion(v string)`

SetUpstreamVersion sets UpstreamVersion field to given value.

### HasUpstreamVersion

`func (o *SourceStatus) HasUpstreamVersion() bool`

HasUpstreamVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


