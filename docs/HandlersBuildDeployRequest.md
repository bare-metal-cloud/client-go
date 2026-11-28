# HandlersBuildDeployRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ref** | Pointer to **string** |  | [optional] 
**RepoFull** | Pointer to **string** |  | [optional] 
**Strategy** | Pointer to [**BuilderDeployStrategy**](BuilderDeployStrategy.md) | Strategy is the optional declared deployment strategy (BAR-5963, FR-K-9 / FR-R-3): rolling (the default) or canary with its four parameters (weights whole percents 1–99, dwell minutes ≥ 1, promote auto|manual). An off-grammar declaration is the typed 422 strategy_invalid BEFORE any binding or provider work — a doomed deploy never starts. | [optional] 
**TriggerId** | Pointer to **int32** |  | [optional] 

## Methods

### NewHandlersBuildDeployRequest

`func NewHandlersBuildDeployRequest() *HandlersBuildDeployRequest`

NewHandlersBuildDeployRequest instantiates a new HandlersBuildDeployRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersBuildDeployRequestWithDefaults

`func NewHandlersBuildDeployRequestWithDefaults() *HandlersBuildDeployRequest`

NewHandlersBuildDeployRequestWithDefaults instantiates a new HandlersBuildDeployRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRef

`func (o *HandlersBuildDeployRequest) GetRef() string`

GetRef returns the Ref field if non-nil, zero value otherwise.

### GetRefOk

`func (o *HandlersBuildDeployRequest) GetRefOk() (*string, bool)`

GetRefOk returns a tuple with the Ref field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRef

`func (o *HandlersBuildDeployRequest) SetRef(v string)`

SetRef sets Ref field to given value.

### HasRef

`func (o *HandlersBuildDeployRequest) HasRef() bool`

HasRef returns a boolean if a field has been set.

### GetRepoFull

`func (o *HandlersBuildDeployRequest) GetRepoFull() string`

GetRepoFull returns the RepoFull field if non-nil, zero value otherwise.

### GetRepoFullOk

`func (o *HandlersBuildDeployRequest) GetRepoFullOk() (*string, bool)`

GetRepoFullOk returns a tuple with the RepoFull field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepoFull

`func (o *HandlersBuildDeployRequest) SetRepoFull(v string)`

SetRepoFull sets RepoFull field to given value.

### HasRepoFull

`func (o *HandlersBuildDeployRequest) HasRepoFull() bool`

HasRepoFull returns a boolean if a field has been set.

### GetStrategy

`func (o *HandlersBuildDeployRequest) GetStrategy() BuilderDeployStrategy`

GetStrategy returns the Strategy field if non-nil, zero value otherwise.

### GetStrategyOk

`func (o *HandlersBuildDeployRequest) GetStrategyOk() (*BuilderDeployStrategy, bool)`

GetStrategyOk returns a tuple with the Strategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrategy

`func (o *HandlersBuildDeployRequest) SetStrategy(v BuilderDeployStrategy)`

SetStrategy sets Strategy field to given value.

### HasStrategy

`func (o *HandlersBuildDeployRequest) HasStrategy() bool`

HasStrategy returns a boolean if a field has been set.

### GetTriggerId

`func (o *HandlersBuildDeployRequest) GetTriggerId() int32`

GetTriggerId returns the TriggerId field if non-nil, zero value otherwise.

### GetTriggerIdOk

`func (o *HandlersBuildDeployRequest) GetTriggerIdOk() (*int32, bool)`

GetTriggerIdOk returns a tuple with the TriggerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerId

`func (o *HandlersBuildDeployRequest) SetTriggerId(v int32)`

SetTriggerId sets TriggerId field to given value.

### HasTriggerId

`func (o *HandlersBuildDeployRequest) HasTriggerId() bool`

HasTriggerId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


