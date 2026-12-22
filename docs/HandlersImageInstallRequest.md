# HandlersImageInstallRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Image** | Pointer to **string** |  | [optional] 
**Port** | Pointer to **int32** |  | [optional] 
**Resources** | Pointer to [**BundleServiceResources**](BundleServiceResources.md) |  | [optional] 

## Methods

### NewHandlersImageInstallRequest

`func NewHandlersImageInstallRequest() *HandlersImageInstallRequest`

NewHandlersImageInstallRequest instantiates a new HandlersImageInstallRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersImageInstallRequestWithDefaults

`func NewHandlersImageInstallRequestWithDefaults() *HandlersImageInstallRequest`

NewHandlersImageInstallRequestWithDefaults instantiates a new HandlersImageInstallRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImage

`func (o *HandlersImageInstallRequest) GetImage() string`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *HandlersImageInstallRequest) GetImageOk() (*string, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *HandlersImageInstallRequest) SetImage(v string)`

SetImage sets Image field to given value.

### HasImage

`func (o *HandlersImageInstallRequest) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetPort

`func (o *HandlersImageInstallRequest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *HandlersImageInstallRequest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *HandlersImageInstallRequest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *HandlersImageInstallRequest) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetResources

`func (o *HandlersImageInstallRequest) GetResources() BundleServiceResources`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *HandlersImageInstallRequest) GetResourcesOk() (*BundleServiceResources, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *HandlersImageInstallRequest) SetResources(v BundleServiceResources)`

SetResources sets Resources field to given value.

### HasResources

`func (o *HandlersImageInstallRequest) HasResources() bool`

HasResources returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


