# HandlersSetClusterWebsiteAccessBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arrival** | Pointer to **string** | Arrival is the answer: public_ips | load_balancer | tunnel. | [optional] 
**TunnelProvider** | Pointer to **string** | TunnelProvider is the tunnel answer&#39;s provider sub-choice (bmc | cloudflare | ngrok); refused on a non-tunnel answer. | [optional] 

## Methods

### NewHandlersSetClusterWebsiteAccessBody

`func NewHandlersSetClusterWebsiteAccessBody() *HandlersSetClusterWebsiteAccessBody`

NewHandlersSetClusterWebsiteAccessBody instantiates a new HandlersSetClusterWebsiteAccessBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersSetClusterWebsiteAccessBodyWithDefaults

`func NewHandlersSetClusterWebsiteAccessBodyWithDefaults() *HandlersSetClusterWebsiteAccessBody`

NewHandlersSetClusterWebsiteAccessBodyWithDefaults instantiates a new HandlersSetClusterWebsiteAccessBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArrival

`func (o *HandlersSetClusterWebsiteAccessBody) GetArrival() string`

GetArrival returns the Arrival field if non-nil, zero value otherwise.

### GetArrivalOk

`func (o *HandlersSetClusterWebsiteAccessBody) GetArrivalOk() (*string, bool)`

GetArrivalOk returns a tuple with the Arrival field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArrival

`func (o *HandlersSetClusterWebsiteAccessBody) SetArrival(v string)`

SetArrival sets Arrival field to given value.

### HasArrival

`func (o *HandlersSetClusterWebsiteAccessBody) HasArrival() bool`

HasArrival returns a boolean if a field has been set.

### GetTunnelProvider

`func (o *HandlersSetClusterWebsiteAccessBody) GetTunnelProvider() string`

GetTunnelProvider returns the TunnelProvider field if non-nil, zero value otherwise.

### GetTunnelProviderOk

`func (o *HandlersSetClusterWebsiteAccessBody) GetTunnelProviderOk() (*string, bool)`

GetTunnelProviderOk returns a tuple with the TunnelProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnelProvider

`func (o *HandlersSetClusterWebsiteAccessBody) SetTunnelProvider(v string)`

SetTunnelProvider sets TunnelProvider field to given value.

### HasTunnelProvider

`func (o *HandlersSetClusterWebsiteAccessBody) HasTunnelProvider() bool`

HasTunnelProvider returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


