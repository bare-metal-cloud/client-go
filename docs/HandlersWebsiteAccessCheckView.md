# HandlersWebsiteAccessCheckView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PortsChecked** | Pointer to **[]int32** | PortsChecked lists the ports the platform actually dialed. | [optional] 
**PortsToOpen** | Pointer to **[]int32** | PortsToOpen lists the checked ports that did not answer (empty unless state is fail). | [optional] 
**State** | Pointer to **string** |  | [optional] 
**Warning** | Pointer to **string** | Warning is the named warning on a fail — what is wrong and the fix (empty otherwise). The public_ips fail carries the probe&#39;s own text; a load_balancer fail carries the named refusal class and names no port (ports_to_open stays empty — nothing was dialed). | [optional] 

## Methods

### NewHandlersWebsiteAccessCheckView

`func NewHandlersWebsiteAccessCheckView() *HandlersWebsiteAccessCheckView`

NewHandlersWebsiteAccessCheckView instantiates a new HandlersWebsiteAccessCheckView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersWebsiteAccessCheckViewWithDefaults

`func NewHandlersWebsiteAccessCheckViewWithDefaults() *HandlersWebsiteAccessCheckView`

NewHandlersWebsiteAccessCheckViewWithDefaults instantiates a new HandlersWebsiteAccessCheckView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPortsChecked

`func (o *HandlersWebsiteAccessCheckView) GetPortsChecked() []int32`

GetPortsChecked returns the PortsChecked field if non-nil, zero value otherwise.

### GetPortsCheckedOk

`func (o *HandlersWebsiteAccessCheckView) GetPortsCheckedOk() (*[]int32, bool)`

GetPortsCheckedOk returns a tuple with the PortsChecked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortsChecked

`func (o *HandlersWebsiteAccessCheckView) SetPortsChecked(v []int32)`

SetPortsChecked sets PortsChecked field to given value.

### HasPortsChecked

`func (o *HandlersWebsiteAccessCheckView) HasPortsChecked() bool`

HasPortsChecked returns a boolean if a field has been set.

### GetPortsToOpen

`func (o *HandlersWebsiteAccessCheckView) GetPortsToOpen() []int32`

GetPortsToOpen returns the PortsToOpen field if non-nil, zero value otherwise.

### GetPortsToOpenOk

`func (o *HandlersWebsiteAccessCheckView) GetPortsToOpenOk() (*[]int32, bool)`

GetPortsToOpenOk returns a tuple with the PortsToOpen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortsToOpen

`func (o *HandlersWebsiteAccessCheckView) SetPortsToOpen(v []int32)`

SetPortsToOpen sets PortsToOpen field to given value.

### HasPortsToOpen

`func (o *HandlersWebsiteAccessCheckView) HasPortsToOpen() bool`

HasPortsToOpen returns a boolean if a field has been set.

### GetState

`func (o *HandlersWebsiteAccessCheckView) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *HandlersWebsiteAccessCheckView) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *HandlersWebsiteAccessCheckView) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *HandlersWebsiteAccessCheckView) HasState() bool`

HasState returns a boolean if a field has been set.

### GetWarning

`func (o *HandlersWebsiteAccessCheckView) GetWarning() string`

GetWarning returns the Warning field if non-nil, zero value otherwise.

### GetWarningOk

`func (o *HandlersWebsiteAccessCheckView) GetWarningOk() (*string, bool)`

GetWarningOk returns a tuple with the Warning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarning

`func (o *HandlersWebsiteAccessCheckView) SetWarning(v string)`

SetWarning sets Warning field to given value.

### HasWarning

`func (o *HandlersWebsiteAccessCheckView) HasWarning() bool`

HasWarning returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


