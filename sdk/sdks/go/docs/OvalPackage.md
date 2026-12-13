# OvalPackage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arch** | Pointer to **string** | The architecture, for Amazon Linux, Oracle Linux and Fedora. | [optional] 
**ModularityLabel** | Pointer to **string** | The module stream, for Red Hat 8 and later. | [optional] 
**Name** | **string** | The package name. | 
**NotFixedYet** | **bool** | True when no fix is released. For Ubuntu this includes packages Canonical says might be affected. | 
**Version** | Pointer to **string** | The version that fixes the definition: versions earlier than it are affected. Absent when no fix exists. | [optional] 

## Methods

### NewOvalPackage

`func NewOvalPackage(name string, notFixedYet bool, ) *OvalPackage`

NewOvalPackage instantiates a new OvalPackage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOvalPackageWithDefaults

`func NewOvalPackageWithDefaults() *OvalPackage`

NewOvalPackageWithDefaults instantiates a new OvalPackage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArch

`func (o *OvalPackage) GetArch() string`

GetArch returns the Arch field if non-nil, zero value otherwise.

### GetArchOk

`func (o *OvalPackage) GetArchOk() (*string, bool)`

GetArchOk returns a tuple with the Arch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArch

`func (o *OvalPackage) SetArch(v string)`

SetArch sets Arch field to given value.

### HasArch

`func (o *OvalPackage) HasArch() bool`

HasArch returns a boolean if a field has been set.

### GetModularityLabel

`func (o *OvalPackage) GetModularityLabel() string`

GetModularityLabel returns the ModularityLabel field if non-nil, zero value otherwise.

### GetModularityLabelOk

`func (o *OvalPackage) GetModularityLabelOk() (*string, bool)`

GetModularityLabelOk returns a tuple with the ModularityLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModularityLabel

`func (o *OvalPackage) SetModularityLabel(v string)`

SetModularityLabel sets ModularityLabel field to given value.

### HasModularityLabel

`func (o *OvalPackage) HasModularityLabel() bool`

HasModularityLabel returns a boolean if a field has been set.

### GetName

`func (o *OvalPackage) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OvalPackage) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OvalPackage) SetName(v string)`

SetName sets Name field to given value.


### GetNotFixedYet

`func (o *OvalPackage) GetNotFixedYet() bool`

GetNotFixedYet returns the NotFixedYet field if non-nil, zero value otherwise.

### GetNotFixedYetOk

`func (o *OvalPackage) GetNotFixedYetOk() (*bool, bool)`

GetNotFixedYetOk returns a tuple with the NotFixedYet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotFixedYet

`func (o *OvalPackage) SetNotFixedYet(v bool)`

SetNotFixedYet sets NotFixedYet field to given value.


### GetVersion

`func (o *OvalPackage) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *OvalPackage) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *OvalPackage) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *OvalPackage) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


