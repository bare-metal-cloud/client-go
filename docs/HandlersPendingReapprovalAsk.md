# HandlersPendingReapprovalAsk

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BinarySha256** | Pointer to **string** | The update ask&#39;s binary pin (BAR-15691): the approve of an UpdateAgent ask re-mints the agent_update token pinned to THESE bytes (the render&#39;s 64-hex rail sha) — without it the mint is refused and the next dispatch re-asks. Empty on every other ask. | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**ExpiresAt** | Pointer to **string** |  | [optional] 
**FwdAddress** | Pointer to **string** |  | [optional] 
**FwdNetwork** | Pointer to **string** | The renewal ask&#39;s forward pin (BAR-9816): the approve of a pinned infra lane&#39;s renewal re-mints with THESE bytes — empty on every other ask. | [optional] 
**MachineId** | Pointer to **string** |  | [optional] 
**OpName** | Pointer to **string** |  | [optional] 
**ReapprovalId** | Pointer to **string** |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 
**SuggestedKind** | Pointer to **string** | SuggestedKind is the mandate class the approve should mint (#4036): the maintenance lanes&#39; strands suggest the renewable maintenance class. | [optional] 

## Methods

### NewHandlersPendingReapprovalAsk

`func NewHandlersPendingReapprovalAsk() *HandlersPendingReapprovalAsk`

NewHandlersPendingReapprovalAsk instantiates a new HandlersPendingReapprovalAsk object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersPendingReapprovalAskWithDefaults

`func NewHandlersPendingReapprovalAskWithDefaults() *HandlersPendingReapprovalAsk`

NewHandlersPendingReapprovalAskWithDefaults instantiates a new HandlersPendingReapprovalAsk object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBinarySha256

`func (o *HandlersPendingReapprovalAsk) GetBinarySha256() string`

GetBinarySha256 returns the BinarySha256 field if non-nil, zero value otherwise.

### GetBinarySha256Ok

`func (o *HandlersPendingReapprovalAsk) GetBinarySha256Ok() (*string, bool)`

GetBinarySha256Ok returns a tuple with the BinarySha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinarySha256

`func (o *HandlersPendingReapprovalAsk) SetBinarySha256(v string)`

SetBinarySha256 sets BinarySha256 field to given value.

### HasBinarySha256

`func (o *HandlersPendingReapprovalAsk) HasBinarySha256() bool`

HasBinarySha256 returns a boolean if a field has been set.

### GetCreatedAt

`func (o *HandlersPendingReapprovalAsk) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HandlersPendingReapprovalAsk) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HandlersPendingReapprovalAsk) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HandlersPendingReapprovalAsk) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetExpiresAt

`func (o *HandlersPendingReapprovalAsk) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *HandlersPendingReapprovalAsk) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *HandlersPendingReapprovalAsk) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *HandlersPendingReapprovalAsk) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetFwdAddress

`func (o *HandlersPendingReapprovalAsk) GetFwdAddress() string`

GetFwdAddress returns the FwdAddress field if non-nil, zero value otherwise.

### GetFwdAddressOk

`func (o *HandlersPendingReapprovalAsk) GetFwdAddressOk() (*string, bool)`

GetFwdAddressOk returns a tuple with the FwdAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFwdAddress

`func (o *HandlersPendingReapprovalAsk) SetFwdAddress(v string)`

SetFwdAddress sets FwdAddress field to given value.

### HasFwdAddress

`func (o *HandlersPendingReapprovalAsk) HasFwdAddress() bool`

HasFwdAddress returns a boolean if a field has been set.

### GetFwdNetwork

`func (o *HandlersPendingReapprovalAsk) GetFwdNetwork() string`

GetFwdNetwork returns the FwdNetwork field if non-nil, zero value otherwise.

### GetFwdNetworkOk

`func (o *HandlersPendingReapprovalAsk) GetFwdNetworkOk() (*string, bool)`

GetFwdNetworkOk returns a tuple with the FwdNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFwdNetwork

`func (o *HandlersPendingReapprovalAsk) SetFwdNetwork(v string)`

SetFwdNetwork sets FwdNetwork field to given value.

### HasFwdNetwork

`func (o *HandlersPendingReapprovalAsk) HasFwdNetwork() bool`

HasFwdNetwork returns a boolean if a field has been set.

### GetMachineId

`func (o *HandlersPendingReapprovalAsk) GetMachineId() string`

GetMachineId returns the MachineId field if non-nil, zero value otherwise.

### GetMachineIdOk

`func (o *HandlersPendingReapprovalAsk) GetMachineIdOk() (*string, bool)`

GetMachineIdOk returns a tuple with the MachineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineId

`func (o *HandlersPendingReapprovalAsk) SetMachineId(v string)`

SetMachineId sets MachineId field to given value.

### HasMachineId

`func (o *HandlersPendingReapprovalAsk) HasMachineId() bool`

HasMachineId returns a boolean if a field has been set.

### GetOpName

`func (o *HandlersPendingReapprovalAsk) GetOpName() string`

GetOpName returns the OpName field if non-nil, zero value otherwise.

### GetOpNameOk

`func (o *HandlersPendingReapprovalAsk) GetOpNameOk() (*string, bool)`

GetOpNameOk returns a tuple with the OpName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpName

`func (o *HandlersPendingReapprovalAsk) SetOpName(v string)`

SetOpName sets OpName field to given value.

### HasOpName

`func (o *HandlersPendingReapprovalAsk) HasOpName() bool`

HasOpName returns a boolean if a field has been set.

### GetReapprovalId

`func (o *HandlersPendingReapprovalAsk) GetReapprovalId() string`

GetReapprovalId returns the ReapprovalId field if non-nil, zero value otherwise.

### GetReapprovalIdOk

`func (o *HandlersPendingReapprovalAsk) GetReapprovalIdOk() (*string, bool)`

GetReapprovalIdOk returns a tuple with the ReapprovalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReapprovalId

`func (o *HandlersPendingReapprovalAsk) SetReapprovalId(v string)`

SetReapprovalId sets ReapprovalId field to given value.

### HasReapprovalId

`func (o *HandlersPendingReapprovalAsk) HasReapprovalId() bool`

HasReapprovalId returns a boolean if a field has been set.

### GetReason

`func (o *HandlersPendingReapprovalAsk) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *HandlersPendingReapprovalAsk) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *HandlersPendingReapprovalAsk) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *HandlersPendingReapprovalAsk) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetSuggestedKind

`func (o *HandlersPendingReapprovalAsk) GetSuggestedKind() string`

GetSuggestedKind returns the SuggestedKind field if non-nil, zero value otherwise.

### GetSuggestedKindOk

`func (o *HandlersPendingReapprovalAsk) GetSuggestedKindOk() (*string, bool)`

GetSuggestedKindOk returns a tuple with the SuggestedKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestedKind

`func (o *HandlersPendingReapprovalAsk) SetSuggestedKind(v string)`

SetSuggestedKind sets SuggestedKind field to given value.

### HasSuggestedKind

`func (o *HandlersPendingReapprovalAsk) HasSuggestedKind() bool`

HasSuggestedKind returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


