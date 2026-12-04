# HandlersClusterWebsiteAccessView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arrival** | Pointer to **string** | Arrival is the stored answer: public_ips | load_balancer | tunnel (empty when the question is unanswered — an honest empty 200). | [optional] 
**Check** | Pointer to [**HandlersWebsiteAccessCheckView**](HandlersWebsiteAccessCheckView.md) | Check is the outside check&#39;s result for the stored answer; nil while the question is unanswered. | [optional] 
**ClusterId** | Pointer to **int32** |  | [optional] 
**SetAt** | Pointer to **string** |  | [optional] 
**SetByUserId** | Pointer to **int32** |  | [optional] 
**TunnelProvider** | Pointer to **string** | TunnelProvider rides only on the tunnel answer. | [optional] 

## Methods

### NewHandlersClusterWebsiteAccessView

`func NewHandlersClusterWebsiteAccessView() *HandlersClusterWebsiteAccessView`

NewHandlersClusterWebsiteAccessView instantiates a new HandlersClusterWebsiteAccessView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersClusterWebsiteAccessViewWithDefaults

`func NewHandlersClusterWebsiteAccessViewWithDefaults() *HandlersClusterWebsiteAccessView`

NewHandlersClusterWebsiteAccessViewWithDefaults instantiates a new HandlersClusterWebsiteAccessView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArrival

`func (o *HandlersClusterWebsiteAccessView) GetArrival() string`

GetArrival returns the Arrival field if non-nil, zero value otherwise.

### GetArrivalOk

`func (o *HandlersClusterWebsiteAccessView) GetArrivalOk() (*string, bool)`

GetArrivalOk returns a tuple with the Arrival field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArrival

`func (o *HandlersClusterWebsiteAccessView) SetArrival(v string)`

SetArrival sets Arrival field to given value.

### HasArrival

`func (o *HandlersClusterWebsiteAccessView) HasArrival() bool`

HasArrival returns a boolean if a field has been set.

### GetCheck

`func (o *HandlersClusterWebsiteAccessView) GetCheck() HandlersWebsiteAccessCheckView`

GetCheck returns the Check field if non-nil, zero value otherwise.

### GetCheckOk

`func (o *HandlersClusterWebsiteAccessView) GetCheckOk() (*HandlersWebsiteAccessCheckView, bool)`

GetCheckOk returns a tuple with the Check field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheck

`func (o *HandlersClusterWebsiteAccessView) SetCheck(v HandlersWebsiteAccessCheckView)`

SetCheck sets Check field to given value.

### HasCheck

`func (o *HandlersClusterWebsiteAccessView) HasCheck() bool`

HasCheck returns a boolean if a field has been set.

### GetClusterId

`func (o *HandlersClusterWebsiteAccessView) GetClusterId() int32`

GetClusterId returns the ClusterId field if non-nil, zero value otherwise.

### GetClusterIdOk

`func (o *HandlersClusterWebsiteAccessView) GetClusterIdOk() (*int32, bool)`

GetClusterIdOk returns a tuple with the ClusterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterId

`func (o *HandlersClusterWebsiteAccessView) SetClusterId(v int32)`

SetClusterId sets ClusterId field to given value.

### HasClusterId

`func (o *HandlersClusterWebsiteAccessView) HasClusterId() bool`

HasClusterId returns a boolean if a field has been set.

### GetSetAt

`func (o *HandlersClusterWebsiteAccessView) GetSetAt() string`

GetSetAt returns the SetAt field if non-nil, zero value otherwise.

### GetSetAtOk

`func (o *HandlersClusterWebsiteAccessView) GetSetAtOk() (*string, bool)`

GetSetAtOk returns a tuple with the SetAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSetAt

`func (o *HandlersClusterWebsiteAccessView) SetSetAt(v string)`

SetSetAt sets SetAt field to given value.

### HasSetAt

`func (o *HandlersClusterWebsiteAccessView) HasSetAt() bool`

HasSetAt returns a boolean if a field has been set.

### GetSetByUserId

`func (o *HandlersClusterWebsiteAccessView) GetSetByUserId() int32`

GetSetByUserId returns the SetByUserId field if non-nil, zero value otherwise.

### GetSetByUserIdOk

`func (o *HandlersClusterWebsiteAccessView) GetSetByUserIdOk() (*int32, bool)`

GetSetByUserIdOk returns a tuple with the SetByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSetByUserId

`func (o *HandlersClusterWebsiteAccessView) SetSetByUserId(v int32)`

SetSetByUserId sets SetByUserId field to given value.

### HasSetByUserId

`func (o *HandlersClusterWebsiteAccessView) HasSetByUserId() bool`

HasSetByUserId returns a boolean if a field has been set.

### GetTunnelProvider

`func (o *HandlersClusterWebsiteAccessView) GetTunnelProvider() string`

GetTunnelProvider returns the TunnelProvider field if non-nil, zero value otherwise.

### GetTunnelProviderOk

`func (o *HandlersClusterWebsiteAccessView) GetTunnelProviderOk() (*string, bool)`

GetTunnelProviderOk returns a tuple with the TunnelProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnelProvider

`func (o *HandlersClusterWebsiteAccessView) SetTunnelProvider(v string)`

SetTunnelProvider sets TunnelProvider field to given value.

### HasTunnelProvider

`func (o *HandlersClusterWebsiteAccessView) HasTunnelProvider() bool`

HasTunnelProvider returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


