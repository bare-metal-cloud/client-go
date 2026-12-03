# HandlersClusterEdgeHostnameView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClusterId** | Pointer to **int32** |  | [optional] 
**ConvergedAt** | Pointer to **string** |  | [optional] 
**Hostname** | Pointer to **string** |  | [optional] 
**PublishAddress** | Pointer to **string** |  | [optional] 
**PublishAddresses** | Pointer to **[]string** | PublishAddresses is BOTH stored families beside the primary (BAR-8346 story S3): the primary first, the second family&#39;s address second — ALWAYS a list (no omitempty): a row without a publish address renders [], never a missing or null field. | [optional] 
**Warning** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersClusterEdgeHostnameView

`func NewHandlersClusterEdgeHostnameView() *HandlersClusterEdgeHostnameView`

NewHandlersClusterEdgeHostnameView instantiates a new HandlersClusterEdgeHostnameView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersClusterEdgeHostnameViewWithDefaults

`func NewHandlersClusterEdgeHostnameViewWithDefaults() *HandlersClusterEdgeHostnameView`

NewHandlersClusterEdgeHostnameViewWithDefaults instantiates a new HandlersClusterEdgeHostnameView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClusterId

`func (o *HandlersClusterEdgeHostnameView) GetClusterId() int32`

GetClusterId returns the ClusterId field if non-nil, zero value otherwise.

### GetClusterIdOk

`func (o *HandlersClusterEdgeHostnameView) GetClusterIdOk() (*int32, bool)`

GetClusterIdOk returns a tuple with the ClusterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterId

`func (o *HandlersClusterEdgeHostnameView) SetClusterId(v int32)`

SetClusterId sets ClusterId field to given value.

### HasClusterId

`func (o *HandlersClusterEdgeHostnameView) HasClusterId() bool`

HasClusterId returns a boolean if a field has been set.

### GetConvergedAt

`func (o *HandlersClusterEdgeHostnameView) GetConvergedAt() string`

GetConvergedAt returns the ConvergedAt field if non-nil, zero value otherwise.

### GetConvergedAtOk

`func (o *HandlersClusterEdgeHostnameView) GetConvergedAtOk() (*string, bool)`

GetConvergedAtOk returns a tuple with the ConvergedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConvergedAt

`func (o *HandlersClusterEdgeHostnameView) SetConvergedAt(v string)`

SetConvergedAt sets ConvergedAt field to given value.

### HasConvergedAt

`func (o *HandlersClusterEdgeHostnameView) HasConvergedAt() bool`

HasConvergedAt returns a boolean if a field has been set.

### GetHostname

`func (o *HandlersClusterEdgeHostnameView) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *HandlersClusterEdgeHostnameView) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *HandlersClusterEdgeHostnameView) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *HandlersClusterEdgeHostnameView) HasHostname() bool`

HasHostname returns a boolean if a field has been set.

### GetPublishAddress

`func (o *HandlersClusterEdgeHostnameView) GetPublishAddress() string`

GetPublishAddress returns the PublishAddress field if non-nil, zero value otherwise.

### GetPublishAddressOk

`func (o *HandlersClusterEdgeHostnameView) GetPublishAddressOk() (*string, bool)`

GetPublishAddressOk returns a tuple with the PublishAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishAddress

`func (o *HandlersClusterEdgeHostnameView) SetPublishAddress(v string)`

SetPublishAddress sets PublishAddress field to given value.

### HasPublishAddress

`func (o *HandlersClusterEdgeHostnameView) HasPublishAddress() bool`

HasPublishAddress returns a boolean if a field has been set.

### GetPublishAddresses

`func (o *HandlersClusterEdgeHostnameView) GetPublishAddresses() []string`

GetPublishAddresses returns the PublishAddresses field if non-nil, zero value otherwise.

### GetPublishAddressesOk

`func (o *HandlersClusterEdgeHostnameView) GetPublishAddressesOk() (*[]string, bool)`

GetPublishAddressesOk returns a tuple with the PublishAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublishAddresses

`func (o *HandlersClusterEdgeHostnameView) SetPublishAddresses(v []string)`

SetPublishAddresses sets PublishAddresses field to given value.

### HasPublishAddresses

`func (o *HandlersClusterEdgeHostnameView) HasPublishAddresses() bool`

HasPublishAddresses returns a boolean if a field has been set.

### GetWarning

`func (o *HandlersClusterEdgeHostnameView) GetWarning() string`

GetWarning returns the Warning field if non-nil, zero value otherwise.

### GetWarningOk

`func (o *HandlersClusterEdgeHostnameView) GetWarningOk() (*string, bool)`

GetWarningOk returns a tuple with the Warning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarning

`func (o *HandlersClusterEdgeHostnameView) SetWarning(v string)`

SetWarning sets Warning field to given value.

### HasWarning

`func (o *HandlersClusterEdgeHostnameView) HasWarning() bool`

HasWarning returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


