# HandlersBuildLedgerRevision

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BuilderImageDigest** | Pointer to **string** |  | [optional] 
**Commit** | Pointer to **string** |  | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**HasPlan** | Pointer to **bool** |  | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**ImageDigest** | Pointer to **string** |  | [optional] 
**Outcome** | Pointer to **string** |  | [optional] 
**RegistryRef** | Pointer to **string** |  | [optional] 
**Revision** | Pointer to **int32** |  | [optional] 
**StrategyKind** | Pointer to **string** |  | [optional] 
**StrategyParams** | Pointer to **map[string]interface{}** | the canary parameters object; the wire is an object, never the RawMessage&#39;s array-of-integers projection | [optional] 
**TriggerSource** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersBuildLedgerRevision

`func NewHandlersBuildLedgerRevision() *HandlersBuildLedgerRevision`

NewHandlersBuildLedgerRevision instantiates a new HandlersBuildLedgerRevision object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersBuildLedgerRevisionWithDefaults

`func NewHandlersBuildLedgerRevisionWithDefaults() *HandlersBuildLedgerRevision`

NewHandlersBuildLedgerRevisionWithDefaults instantiates a new HandlersBuildLedgerRevision object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuilderImageDigest

`func (o *HandlersBuildLedgerRevision) GetBuilderImageDigest() string`

GetBuilderImageDigest returns the BuilderImageDigest field if non-nil, zero value otherwise.

### GetBuilderImageDigestOk

`func (o *HandlersBuildLedgerRevision) GetBuilderImageDigestOk() (*string, bool)`

GetBuilderImageDigestOk returns a tuple with the BuilderImageDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuilderImageDigest

`func (o *HandlersBuildLedgerRevision) SetBuilderImageDigest(v string)`

SetBuilderImageDigest sets BuilderImageDigest field to given value.

### HasBuilderImageDigest

`func (o *HandlersBuildLedgerRevision) HasBuilderImageDigest() bool`

HasBuilderImageDigest returns a boolean if a field has been set.

### GetCommit

`func (o *HandlersBuildLedgerRevision) GetCommit() string`

GetCommit returns the Commit field if non-nil, zero value otherwise.

### GetCommitOk

`func (o *HandlersBuildLedgerRevision) GetCommitOk() (*string, bool)`

GetCommitOk returns a tuple with the Commit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommit

`func (o *HandlersBuildLedgerRevision) SetCommit(v string)`

SetCommit sets Commit field to given value.

### HasCommit

`func (o *HandlersBuildLedgerRevision) HasCommit() bool`

HasCommit returns a boolean if a field has been set.

### GetCreatedAt

`func (o *HandlersBuildLedgerRevision) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HandlersBuildLedgerRevision) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HandlersBuildLedgerRevision) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HandlersBuildLedgerRevision) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetHasPlan

`func (o *HandlersBuildLedgerRevision) GetHasPlan() bool`

GetHasPlan returns the HasPlan field if non-nil, zero value otherwise.

### GetHasPlanOk

`func (o *HandlersBuildLedgerRevision) GetHasPlanOk() (*bool, bool)`

GetHasPlanOk returns a tuple with the HasPlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPlan

`func (o *HandlersBuildLedgerRevision) SetHasPlan(v bool)`

SetHasPlan sets HasPlan field to given value.

### HasHasPlan

`func (o *HandlersBuildLedgerRevision) HasHasPlan() bool`

HasHasPlan returns a boolean if a field has been set.

### GetId

`func (o *HandlersBuildLedgerRevision) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *HandlersBuildLedgerRevision) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *HandlersBuildLedgerRevision) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *HandlersBuildLedgerRevision) HasId() bool`

HasId returns a boolean if a field has been set.

### GetImageDigest

`func (o *HandlersBuildLedgerRevision) GetImageDigest() string`

GetImageDigest returns the ImageDigest field if non-nil, zero value otherwise.

### GetImageDigestOk

`func (o *HandlersBuildLedgerRevision) GetImageDigestOk() (*string, bool)`

GetImageDigestOk returns a tuple with the ImageDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageDigest

`func (o *HandlersBuildLedgerRevision) SetImageDigest(v string)`

SetImageDigest sets ImageDigest field to given value.

### HasImageDigest

`func (o *HandlersBuildLedgerRevision) HasImageDigest() bool`

HasImageDigest returns a boolean if a field has been set.

### GetOutcome

`func (o *HandlersBuildLedgerRevision) GetOutcome() string`

GetOutcome returns the Outcome field if non-nil, zero value otherwise.

### GetOutcomeOk

`func (o *HandlersBuildLedgerRevision) GetOutcomeOk() (*string, bool)`

GetOutcomeOk returns a tuple with the Outcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcome

`func (o *HandlersBuildLedgerRevision) SetOutcome(v string)`

SetOutcome sets Outcome field to given value.

### HasOutcome

`func (o *HandlersBuildLedgerRevision) HasOutcome() bool`

HasOutcome returns a boolean if a field has been set.

### GetRegistryRef

`func (o *HandlersBuildLedgerRevision) GetRegistryRef() string`

GetRegistryRef returns the RegistryRef field if non-nil, zero value otherwise.

### GetRegistryRefOk

`func (o *HandlersBuildLedgerRevision) GetRegistryRefOk() (*string, bool)`

GetRegistryRefOk returns a tuple with the RegistryRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistryRef

`func (o *HandlersBuildLedgerRevision) SetRegistryRef(v string)`

SetRegistryRef sets RegistryRef field to given value.

### HasRegistryRef

`func (o *HandlersBuildLedgerRevision) HasRegistryRef() bool`

HasRegistryRef returns a boolean if a field has been set.

### GetRevision

`func (o *HandlersBuildLedgerRevision) GetRevision() int32`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *HandlersBuildLedgerRevision) GetRevisionOk() (*int32, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *HandlersBuildLedgerRevision) SetRevision(v int32)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *HandlersBuildLedgerRevision) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetStrategyKind

`func (o *HandlersBuildLedgerRevision) GetStrategyKind() string`

GetStrategyKind returns the StrategyKind field if non-nil, zero value otherwise.

### GetStrategyKindOk

`func (o *HandlersBuildLedgerRevision) GetStrategyKindOk() (*string, bool)`

GetStrategyKindOk returns a tuple with the StrategyKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrategyKind

`func (o *HandlersBuildLedgerRevision) SetStrategyKind(v string)`

SetStrategyKind sets StrategyKind field to given value.

### HasStrategyKind

`func (o *HandlersBuildLedgerRevision) HasStrategyKind() bool`

HasStrategyKind returns a boolean if a field has been set.

### GetStrategyParams

`func (o *HandlersBuildLedgerRevision) GetStrategyParams() map[string]interface{}`

GetStrategyParams returns the StrategyParams field if non-nil, zero value otherwise.

### GetStrategyParamsOk

`func (o *HandlersBuildLedgerRevision) GetStrategyParamsOk() (*map[string]interface{}, bool)`

GetStrategyParamsOk returns a tuple with the StrategyParams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrategyParams

`func (o *HandlersBuildLedgerRevision) SetStrategyParams(v map[string]interface{})`

SetStrategyParams sets StrategyParams field to given value.

### HasStrategyParams

`func (o *HandlersBuildLedgerRevision) HasStrategyParams() bool`

HasStrategyParams returns a boolean if a field has been set.

### GetTriggerSource

`func (o *HandlersBuildLedgerRevision) GetTriggerSource() string`

GetTriggerSource returns the TriggerSource field if non-nil, zero value otherwise.

### GetTriggerSourceOk

`func (o *HandlersBuildLedgerRevision) GetTriggerSourceOk() (*string, bool)`

GetTriggerSourceOk returns a tuple with the TriggerSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerSource

`func (o *HandlersBuildLedgerRevision) SetTriggerSource(v string)`

SetTriggerSource sets TriggerSource field to given value.

### HasTriggerSource

`func (o *HandlersBuildLedgerRevision) HasTriggerSource() bool`

HasTriggerSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


