# BundleServiceQuantity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cpu** | Pointer to **string** | CPU is the CPU quantity (\&quot;250m\&quot;, \&quot;1\&quot;). | [optional] 
**Memory** | Pointer to **string** | Memory is the memory quantity (\&quot;64Mi\&quot;, \&quot;512M\&quot;). | [optional] 

## Methods

### NewBundleServiceQuantity

`func NewBundleServiceQuantity() *BundleServiceQuantity`

NewBundleServiceQuantity instantiates a new BundleServiceQuantity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBundleServiceQuantityWithDefaults

`func NewBundleServiceQuantityWithDefaults() *BundleServiceQuantity`

NewBundleServiceQuantityWithDefaults instantiates a new BundleServiceQuantity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCpu

`func (o *BundleServiceQuantity) GetCpu() string`

GetCpu returns the Cpu field if non-nil, zero value otherwise.

### GetCpuOk

`func (o *BundleServiceQuantity) GetCpuOk() (*string, bool)`

GetCpuOk returns a tuple with the Cpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpu

`func (o *BundleServiceQuantity) SetCpu(v string)`

SetCpu sets Cpu field to given value.

### HasCpu

`func (o *BundleServiceQuantity) HasCpu() bool`

HasCpu returns a boolean if a field has been set.

### GetMemory

`func (o *BundleServiceQuantity) GetMemory() string`

GetMemory returns the Memory field if non-nil, zero value otherwise.

### GetMemoryOk

`func (o *BundleServiceQuantity) GetMemoryOk() (*string, bool)`

GetMemoryOk returns a tuple with the Memory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemory

`func (o *BundleServiceQuantity) SetMemory(v string)`

SetMemory sets Memory field to given value.

### HasMemory

`func (o *BundleServiceQuantity) HasMemory() bool`

HasMemory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


