# HandlersDatabaseBackupStartedResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DatabaseId** | Pointer to **int32** | DatabaseID echoes the service the backup was asked for. | [optional] 
**JobId** | Pointer to **string** | JobID is the on-demand backup&#39;s job reference — the id GET /jobs/:job_id answers under, minted in the caller&#39;s org/project. | [optional] 
**Message** | Pointer to **string** | Message is the enqueue confirmation for the customer. | [optional] 

## Methods

### NewHandlersDatabaseBackupStartedResponse

`func NewHandlersDatabaseBackupStartedResponse() *HandlersDatabaseBackupStartedResponse`

NewHandlersDatabaseBackupStartedResponse instantiates a new HandlersDatabaseBackupStartedResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseBackupStartedResponseWithDefaults

`func NewHandlersDatabaseBackupStartedResponseWithDefaults() *HandlersDatabaseBackupStartedResponse`

NewHandlersDatabaseBackupStartedResponseWithDefaults instantiates a new HandlersDatabaseBackupStartedResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatabaseId

`func (o *HandlersDatabaseBackupStartedResponse) GetDatabaseId() int32`

GetDatabaseId returns the DatabaseId field if non-nil, zero value otherwise.

### GetDatabaseIdOk

`func (o *HandlersDatabaseBackupStartedResponse) GetDatabaseIdOk() (*int32, bool)`

GetDatabaseIdOk returns a tuple with the DatabaseId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseId

`func (o *HandlersDatabaseBackupStartedResponse) SetDatabaseId(v int32)`

SetDatabaseId sets DatabaseId field to given value.

### HasDatabaseId

`func (o *HandlersDatabaseBackupStartedResponse) HasDatabaseId() bool`

HasDatabaseId returns a boolean if a field has been set.

### GetJobId

`func (o *HandlersDatabaseBackupStartedResponse) GetJobId() string`

GetJobId returns the JobId field if non-nil, zero value otherwise.

### GetJobIdOk

`func (o *HandlersDatabaseBackupStartedResponse) GetJobIdOk() (*string, bool)`

GetJobIdOk returns a tuple with the JobId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobId

`func (o *HandlersDatabaseBackupStartedResponse) SetJobId(v string)`

SetJobId sets JobId field to given value.

### HasJobId

`func (o *HandlersDatabaseBackupStartedResponse) HasJobId() bool`

HasJobId returns a boolean if a field has been set.

### GetMessage

`func (o *HandlersDatabaseBackupStartedResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *HandlersDatabaseBackupStartedResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *HandlersDatabaseBackupStartedResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *HandlersDatabaseBackupStartedResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


