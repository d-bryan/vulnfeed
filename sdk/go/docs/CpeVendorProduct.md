# CpeVendorProduct

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Product** | **string** | Product, as the CPE well-formed name stores it (special characters escaped with a backslash). | 
**Vendor** | **string** | Vendor, as the CPE well-formed name stores it (special characters escaped with a backslash). | 

## Methods

### NewCpeVendorProduct

`func NewCpeVendorProduct(product string, vendor string, ) *CpeVendorProduct`

NewCpeVendorProduct instantiates a new CpeVendorProduct object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCpeVendorProductWithDefaults

`func NewCpeVendorProductWithDefaults() *CpeVendorProduct`

NewCpeVendorProductWithDefaults instantiates a new CpeVendorProduct object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProduct

`func (o *CpeVendorProduct) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *CpeVendorProduct) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *CpeVendorProduct) SetProduct(v string)`

SetProduct sets Product field to given value.


### GetVendor

`func (o *CpeVendorProduct) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *CpeVendorProduct) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *CpeVendorProduct) SetVendor(v string)`

SetVendor sets Vendor field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


