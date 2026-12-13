# MitreMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CvssV2** | Pointer to [**CveCvss2**](CveCvss2.md) |  | [optional] 
**CvssV30** | Pointer to [**CveCvss3**](CveCvss3.md) |  | [optional] 
**CvssV31** | Pointer to [**CveCvss3**](CveCvss3.md) |  | [optional] 
**CvssV40** | Pointer to [**CveCvss40**](CveCvss40.md) |  | [optional] 
**Format** | Pointer to **string** |  | [optional] 
**Kev** | Pointer to [**MitreKev**](MitreKev.md) |  | [optional] 
**Ssvc** | Pointer to [**MitreSsvc**](MitreSsvc.md) |  | [optional] 

## Methods

### NewMitreMetric

`func NewMitreMetric() *MitreMetric`

NewMitreMetric instantiates a new MitreMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMitreMetricWithDefaults

`func NewMitreMetricWithDefaults() *MitreMetric`

NewMitreMetricWithDefaults instantiates a new MitreMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCvssV2

`func (o *MitreMetric) GetCvssV2() CveCvss2`

GetCvssV2 returns the CvssV2 field if non-nil, zero value otherwise.

### GetCvssV2Ok

`func (o *MitreMetric) GetCvssV2Ok() (*CveCvss2, bool)`

GetCvssV2Ok returns a tuple with the CvssV2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvssV2

`func (o *MitreMetric) SetCvssV2(v CveCvss2)`

SetCvssV2 sets CvssV2 field to given value.

### HasCvssV2

`func (o *MitreMetric) HasCvssV2() bool`

HasCvssV2 returns a boolean if a field has been set.

### GetCvssV30

`func (o *MitreMetric) GetCvssV30() CveCvss3`

GetCvssV30 returns the CvssV30 field if non-nil, zero value otherwise.

### GetCvssV30Ok

`func (o *MitreMetric) GetCvssV30Ok() (*CveCvss3, bool)`

GetCvssV30Ok returns a tuple with the CvssV30 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvssV30

`func (o *MitreMetric) SetCvssV30(v CveCvss3)`

SetCvssV30 sets CvssV30 field to given value.

### HasCvssV30

`func (o *MitreMetric) HasCvssV30() bool`

HasCvssV30 returns a boolean if a field has been set.

### GetCvssV31

`func (o *MitreMetric) GetCvssV31() CveCvss3`

GetCvssV31 returns the CvssV31 field if non-nil, zero value otherwise.

### GetCvssV31Ok

`func (o *MitreMetric) GetCvssV31Ok() (*CveCvss3, bool)`

GetCvssV31Ok returns a tuple with the CvssV31 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvssV31

`func (o *MitreMetric) SetCvssV31(v CveCvss3)`

SetCvssV31 sets CvssV31 field to given value.

### HasCvssV31

`func (o *MitreMetric) HasCvssV31() bool`

HasCvssV31 returns a boolean if a field has been set.

### GetCvssV40

`func (o *MitreMetric) GetCvssV40() CveCvss40`

GetCvssV40 returns the CvssV40 field if non-nil, zero value otherwise.

### GetCvssV40Ok

`func (o *MitreMetric) GetCvssV40Ok() (*CveCvss40, bool)`

GetCvssV40Ok returns a tuple with the CvssV40 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCvssV40

`func (o *MitreMetric) SetCvssV40(v CveCvss40)`

SetCvssV40 sets CvssV40 field to given value.

### HasCvssV40

`func (o *MitreMetric) HasCvssV40() bool`

HasCvssV40 returns a boolean if a field has been set.

### GetFormat

`func (o *MitreMetric) GetFormat() string`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *MitreMetric) GetFormatOk() (*string, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *MitreMetric) SetFormat(v string)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *MitreMetric) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetKev

`func (o *MitreMetric) GetKev() MitreKev`

GetKev returns the Kev field if non-nil, zero value otherwise.

### GetKevOk

`func (o *MitreMetric) GetKevOk() (*MitreKev, bool)`

GetKevOk returns a tuple with the Kev field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKev

`func (o *MitreMetric) SetKev(v MitreKev)`

SetKev sets Kev field to given value.

### HasKev

`func (o *MitreMetric) HasKev() bool`

HasKev returns a boolean if a field has been set.

### GetSsvc

`func (o *MitreMetric) GetSsvc() MitreSsvc`

GetSsvc returns the Ssvc field if non-nil, zero value otherwise.

### GetSsvcOk

`func (o *MitreMetric) GetSsvcOk() (*MitreSsvc, bool)`

GetSsvcOk returns a tuple with the Ssvc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsvc

`func (o *MitreMetric) SetSsvc(v MitreSsvc)`

SetSsvc sets Ssvc field to given value.

### HasSsvc

`func (o *MitreMetric) HasSsvc() bool`

HasSsvc returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


