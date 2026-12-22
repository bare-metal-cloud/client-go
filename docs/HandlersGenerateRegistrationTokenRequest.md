# HandlersGenerateRegistrationTokenRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClusterName** | **string** |  | 
**ClusterType** | **string** |  | 
**GuardPubkey** | Pointer to **string** | Guard enrollment (BAR-12758): the caller&#39;s vault-derived PUBLIC key and optional per-user mint roster — the server never sees the guard key itself (BAR-6803). Same validation as the manifest render&#39;s guardPubkey/guardRoster query params. | [optional] 
**GuardRoster** | Pointer to **string** | comma-separated base64-std 32-byte Ed25519 public keys | [optional] 
**Provider** | Pointer to **string** |  | [optional] 
**Region** | Pointer to **string** |  | [optional] 
**VmName** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersGenerateRegistrationTokenRequest

`func NewHandlersGenerateRegistrationTokenRequest(clusterName string, clusterType string, ) *HandlersGenerateRegistrationTokenRequest`

NewHandlersGenerateRegistrationTokenRequest instantiates a new HandlersGenerateRegistrationTokenRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersGenerateRegistrationTokenRequestWithDefaults

`func NewHandlersGenerateRegistrationTokenRequestWithDefaults() *HandlersGenerateRegistrationTokenRequest`

NewHandlersGenerateRegistrationTokenRequestWithDefaults instantiates a new HandlersGenerateRegistrationTokenRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClusterName

`func (o *HandlersGenerateRegistrationTokenRequest) GetClusterName() string`

GetClusterName returns the ClusterName field if non-nil, zero value otherwise.

### GetClusterNameOk

`func (o *HandlersGenerateRegistrationTokenRequest) GetClusterNameOk() (*string, bool)`

GetClusterNameOk returns a tuple with the ClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterName

`func (o *HandlersGenerateRegistrationTokenRequest) SetClusterName(v string)`

SetClusterName sets ClusterName field to given value.


### GetClusterType

`func (o *HandlersGenerateRegistrationTokenRequest) GetClusterType() string`

GetClusterType returns the ClusterType field if non-nil, zero value otherwise.

### GetClusterTypeOk

`func (o *HandlersGenerateRegistrationTokenRequest) GetClusterTypeOk() (*string, bool)`

GetClusterTypeOk returns a tuple with the ClusterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterType

`func (o *HandlersGenerateRegistrationTokenRequest) SetClusterType(v string)`

SetClusterType sets ClusterType field to given value.


### GetGuardPubkey

`func (o *HandlersGenerateRegistrationTokenRequest) GetGuardPubkey() string`

GetGuardPubkey returns the GuardPubkey field if non-nil, zero value otherwise.

### GetGuardPubkeyOk

`func (o *HandlersGenerateRegistrationTokenRequest) GetGuardPubkeyOk() (*string, bool)`

GetGuardPubkeyOk returns a tuple with the GuardPubkey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardPubkey

`func (o *HandlersGenerateRegistrationTokenRequest) SetGuardPubkey(v string)`

SetGuardPubkey sets GuardPubkey field to given value.

### HasGuardPubkey

`func (o *HandlersGenerateRegistrationTokenRequest) HasGuardPubkey() bool`

HasGuardPubkey returns a boolean if a field has been set.

### GetGuardRoster

`func (o *HandlersGenerateRegistrationTokenRequest) GetGuardRoster() string`

GetGuardRoster returns the GuardRoster field if non-nil, zero value otherwise.

### GetGuardRosterOk

`func (o *HandlersGenerateRegistrationTokenRequest) GetGuardRosterOk() (*string, bool)`

GetGuardRosterOk returns a tuple with the GuardRoster field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardRoster

`func (o *HandlersGenerateRegistrationTokenRequest) SetGuardRoster(v string)`

SetGuardRoster sets GuardRoster field to given value.

### HasGuardRoster

`func (o *HandlersGenerateRegistrationTokenRequest) HasGuardRoster() bool`

HasGuardRoster returns a boolean if a field has been set.

### GetProvider

`func (o *HandlersGenerateRegistrationTokenRequest) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *HandlersGenerateRegistrationTokenRequest) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *HandlersGenerateRegistrationTokenRequest) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *HandlersGenerateRegistrationTokenRequest) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetRegion

`func (o *HandlersGenerateRegistrationTokenRequest) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *HandlersGenerateRegistrationTokenRequest) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *HandlersGenerateRegistrationTokenRequest) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *HandlersGenerateRegistrationTokenRequest) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetVmName

`func (o *HandlersGenerateRegistrationTokenRequest) GetVmName() string`

GetVmName returns the VmName field if non-nil, zero value otherwise.

### GetVmNameOk

`func (o *HandlersGenerateRegistrationTokenRequest) GetVmNameOk() (*string, bool)`

GetVmNameOk returns a tuple with the VmName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVmName

`func (o *HandlersGenerateRegistrationTokenRequest) SetVmName(v string)`

SetVmName sets VmName field to given value.

### HasVmName

`func (o *HandlersGenerateRegistrationTokenRequest) HasVmName() bool`

HasVmName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


