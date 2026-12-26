# HandlersImportVMRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** |  | [optional] 
**GuardDeliveredByCaller** | Pointer to **bool** | GuardDeliveredByCaller (BAR-14458 ruling b): the caller declares it delivers the guard material itself — the console&#39;s import page sends the guard_pubkey/guard_roster it derives from the held vault key on this same request (BAR-16423). True skips the guard-posture refusal for a key-less mint (locked vault or an older console): the mint then stays key-less on a fingerprint-only org, or renders the org&#39;s recorded key when its record holds raw material, and the machine&#39;s own guard gate stays the enforcement. | [optional] 
**GuardPubkey** | Pointer to **string** | Guard enrollment material (BAR-12758): the caller&#39;s vault-derived PUBLIC key (+ optional mint roster). Same vocabulary and validation as the manifest route&#39;s query params; the server never sees the guard key (BAR-6803) — a caller holding the vault key derives the pair on its own machine and passes the public half. | [optional] 
**GuardRoster** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**PublicIp** | Pointer to **string** |  | [optional] 
**SshConnection** | Pointer to [**HandlersSSHConnectionRequest**](HandlersSSHConnectionRequest.md) |  | [optional] 

## Methods

### NewHandlersImportVMRequest

`func NewHandlersImportVMRequest() *HandlersImportVMRequest`

NewHandlersImportVMRequest instantiates a new HandlersImportVMRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersImportVMRequestWithDefaults

`func NewHandlersImportVMRequestWithDefaults() *HandlersImportVMRequest`

NewHandlersImportVMRequestWithDefaults instantiates a new HandlersImportVMRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *HandlersImportVMRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *HandlersImportVMRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *HandlersImportVMRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *HandlersImportVMRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetGuardDeliveredByCaller

`func (o *HandlersImportVMRequest) GetGuardDeliveredByCaller() bool`

GetGuardDeliveredByCaller returns the GuardDeliveredByCaller field if non-nil, zero value otherwise.

### GetGuardDeliveredByCallerOk

`func (o *HandlersImportVMRequest) GetGuardDeliveredByCallerOk() (*bool, bool)`

GetGuardDeliveredByCallerOk returns a tuple with the GuardDeliveredByCaller field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardDeliveredByCaller

`func (o *HandlersImportVMRequest) SetGuardDeliveredByCaller(v bool)`

SetGuardDeliveredByCaller sets GuardDeliveredByCaller field to given value.

### HasGuardDeliveredByCaller

`func (o *HandlersImportVMRequest) HasGuardDeliveredByCaller() bool`

HasGuardDeliveredByCaller returns a boolean if a field has been set.

### GetGuardPubkey

`func (o *HandlersImportVMRequest) GetGuardPubkey() string`

GetGuardPubkey returns the GuardPubkey field if non-nil, zero value otherwise.

### GetGuardPubkeyOk

`func (o *HandlersImportVMRequest) GetGuardPubkeyOk() (*string, bool)`

GetGuardPubkeyOk returns a tuple with the GuardPubkey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardPubkey

`func (o *HandlersImportVMRequest) SetGuardPubkey(v string)`

SetGuardPubkey sets GuardPubkey field to given value.

### HasGuardPubkey

`func (o *HandlersImportVMRequest) HasGuardPubkey() bool`

HasGuardPubkey returns a boolean if a field has been set.

### GetGuardRoster

`func (o *HandlersImportVMRequest) GetGuardRoster() string`

GetGuardRoster returns the GuardRoster field if non-nil, zero value otherwise.

### GetGuardRosterOk

`func (o *HandlersImportVMRequest) GetGuardRosterOk() (*string, bool)`

GetGuardRosterOk returns a tuple with the GuardRoster field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardRoster

`func (o *HandlersImportVMRequest) SetGuardRoster(v string)`

SetGuardRoster sets GuardRoster field to given value.

### HasGuardRoster

`func (o *HandlersImportVMRequest) HasGuardRoster() bool`

HasGuardRoster returns a boolean if a field has been set.

### GetName

`func (o *HandlersImportVMRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HandlersImportVMRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HandlersImportVMRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HandlersImportVMRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPublicIp

`func (o *HandlersImportVMRequest) GetPublicIp() string`

GetPublicIp returns the PublicIp field if non-nil, zero value otherwise.

### GetPublicIpOk

`func (o *HandlersImportVMRequest) GetPublicIpOk() (*string, bool)`

GetPublicIpOk returns a tuple with the PublicIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIp

`func (o *HandlersImportVMRequest) SetPublicIp(v string)`

SetPublicIp sets PublicIp field to given value.

### HasPublicIp

`func (o *HandlersImportVMRequest) HasPublicIp() bool`

HasPublicIp returns a boolean if a field has been set.

### GetSshConnection

`func (o *HandlersImportVMRequest) GetSshConnection() HandlersSSHConnectionRequest`

GetSshConnection returns the SshConnection field if non-nil, zero value otherwise.

### GetSshConnectionOk

`func (o *HandlersImportVMRequest) GetSshConnectionOk() (*HandlersSSHConnectionRequest, bool)`

GetSshConnectionOk returns a tuple with the SshConnection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSshConnection

`func (o *HandlersImportVMRequest) SetSshConnection(v HandlersSSHConnectionRequest)`

SetSshConnection sets SshConnection field to given value.

### HasSshConnection

`func (o *HandlersImportVMRequest) HasSshConnection() bool`

HasSshConnection returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


