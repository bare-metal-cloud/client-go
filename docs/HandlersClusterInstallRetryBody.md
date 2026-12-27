# HandlersClusterInstallRetryBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentUpdates** | Pointer to [**[]HandlersGuardTokenRequest**](HandlersGuardTokenRequest.md) |  | [optional] 
**JobId** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersClusterInstallRetryBody

`func NewHandlersClusterInstallRetryBody() *HandlersClusterInstallRetryBody`

NewHandlersClusterInstallRetryBody instantiates a new HandlersClusterInstallRetryBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersClusterInstallRetryBodyWithDefaults

`func NewHandlersClusterInstallRetryBodyWithDefaults() *HandlersClusterInstallRetryBody`

NewHandlersClusterInstallRetryBodyWithDefaults instantiates a new HandlersClusterInstallRetryBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentUpdates

`func (o *HandlersClusterInstallRetryBody) GetAgentUpdates() []HandlersGuardTokenRequest`

GetAgentUpdates returns the AgentUpdates field if non-nil, zero value otherwise.

### GetAgentUpdatesOk

`func (o *HandlersClusterInstallRetryBody) GetAgentUpdatesOk() (*[]HandlersGuardTokenRequest, bool)`

GetAgentUpdatesOk returns a tuple with the AgentUpdates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentUpdates

`func (o *HandlersClusterInstallRetryBody) SetAgentUpdates(v []HandlersGuardTokenRequest)`

SetAgentUpdates sets AgentUpdates field to given value.

### HasAgentUpdates

`func (o *HandlersClusterInstallRetryBody) HasAgentUpdates() bool`

HasAgentUpdates returns a boolean if a field has been set.

### GetJobId

`func (o *HandlersClusterInstallRetryBody) GetJobId() string`

GetJobId returns the JobId field if non-nil, zero value otherwise.

### GetJobIdOk

`func (o *HandlersClusterInstallRetryBody) GetJobIdOk() (*string, bool)`

GetJobIdOk returns a tuple with the JobId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobId

`func (o *HandlersClusterInstallRetryBody) SetJobId(v string)`

SetJobId sets JobId field to given value.

### HasJobId

`func (o *HandlersClusterInstallRetryBody) HasJobId() bool`

HasJobId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


