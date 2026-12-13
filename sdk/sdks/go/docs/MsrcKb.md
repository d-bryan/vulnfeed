# MsrcKb

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Article** | **string** | The KB article number, such as 5040442, or a label such as Release Notes. | 
**ArticleUrl** | Pointer to **string** | The KB article&#39;s page. | [optional] 
**DownloadUrl** | Pointer to **string** | Where to download the update. | [optional] 
**FixedBuild** | Pointer to **string** | The first build that has the fix. | [optional] 
**RestartRequired** | Pointer to **string** | Whether installing it needs a restart, as published. | [optional] 
**SubType** | Pointer to **string** | The kind of update, such as Security Update. | [optional] 

## Methods

### NewMsrcKb

`func NewMsrcKb(article string, ) *MsrcKb`

NewMsrcKb instantiates a new MsrcKb object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMsrcKbWithDefaults

`func NewMsrcKbWithDefaults() *MsrcKb`

NewMsrcKbWithDefaults instantiates a new MsrcKb object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArticle

`func (o *MsrcKb) GetArticle() string`

GetArticle returns the Article field if non-nil, zero value otherwise.

### GetArticleOk

`func (o *MsrcKb) GetArticleOk() (*string, bool)`

GetArticleOk returns a tuple with the Article field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArticle

`func (o *MsrcKb) SetArticle(v string)`

SetArticle sets Article field to given value.


### GetArticleUrl

`func (o *MsrcKb) GetArticleUrl() string`

GetArticleUrl returns the ArticleUrl field if non-nil, zero value otherwise.

### GetArticleUrlOk

`func (o *MsrcKb) GetArticleUrlOk() (*string, bool)`

GetArticleUrlOk returns a tuple with the ArticleUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArticleUrl

`func (o *MsrcKb) SetArticleUrl(v string)`

SetArticleUrl sets ArticleUrl field to given value.

### HasArticleUrl

`func (o *MsrcKb) HasArticleUrl() bool`

HasArticleUrl returns a boolean if a field has been set.

### GetDownloadUrl

`func (o *MsrcKb) GetDownloadUrl() string`

GetDownloadUrl returns the DownloadUrl field if non-nil, zero value otherwise.

### GetDownloadUrlOk

`func (o *MsrcKb) GetDownloadUrlOk() (*string, bool)`

GetDownloadUrlOk returns a tuple with the DownloadUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadUrl

`func (o *MsrcKb) SetDownloadUrl(v string)`

SetDownloadUrl sets DownloadUrl field to given value.

### HasDownloadUrl

`func (o *MsrcKb) HasDownloadUrl() bool`

HasDownloadUrl returns a boolean if a field has been set.

### GetFixedBuild

`func (o *MsrcKb) GetFixedBuild() string`

GetFixedBuild returns the FixedBuild field if non-nil, zero value otherwise.

### GetFixedBuildOk

`func (o *MsrcKb) GetFixedBuildOk() (*string, bool)`

GetFixedBuildOk returns a tuple with the FixedBuild field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedBuild

`func (o *MsrcKb) SetFixedBuild(v string)`

SetFixedBuild sets FixedBuild field to given value.

### HasFixedBuild

`func (o *MsrcKb) HasFixedBuild() bool`

HasFixedBuild returns a boolean if a field has been set.

### GetRestartRequired

`func (o *MsrcKb) GetRestartRequired() string`

GetRestartRequired returns the RestartRequired field if non-nil, zero value otherwise.

### GetRestartRequiredOk

`func (o *MsrcKb) GetRestartRequiredOk() (*string, bool)`

GetRestartRequiredOk returns a tuple with the RestartRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestartRequired

`func (o *MsrcKb) SetRestartRequired(v string)`

SetRestartRequired sets RestartRequired field to given value.

### HasRestartRequired

`func (o *MsrcKb) HasRestartRequired() bool`

HasRestartRequired returns a boolean if a field has been set.

### GetSubType

`func (o *MsrcKb) GetSubType() string`

GetSubType returns the SubType field if non-nil, zero value otherwise.

### GetSubTypeOk

`func (o *MsrcKb) GetSubTypeOk() (*string, bool)`

GetSubTypeOk returns a tuple with the SubType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubType

`func (o *MsrcKb) SetSubType(v string)`

SetSubType sets SubType field to given value.

### HasSubType

`func (o *MsrcKb) HasSubType() bool`

HasSubType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


