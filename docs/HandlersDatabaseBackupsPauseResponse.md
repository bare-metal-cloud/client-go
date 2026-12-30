# HandlersDatabaseBackupsPauseResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupsPaused** | Pointer to [**HandlersBackupsPausedVerdict**](HandlersBackupsPausedVerdict.md) | BackupsPaused is the stored pause verdict — who paused backups and when. Null when backups are not paused: a fresh database, and every resume answer that cleared the pause. | [optional] 

## Methods

### NewHandlersDatabaseBackupsPauseResponse

`func NewHandlersDatabaseBackupsPauseResponse() *HandlersDatabaseBackupsPauseResponse`

NewHandlersDatabaseBackupsPauseResponse instantiates a new HandlersDatabaseBackupsPauseResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseBackupsPauseResponseWithDefaults

`func NewHandlersDatabaseBackupsPauseResponseWithDefaults() *HandlersDatabaseBackupsPauseResponse`

NewHandlersDatabaseBackupsPauseResponseWithDefaults instantiates a new HandlersDatabaseBackupsPauseResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupsPaused

`func (o *HandlersDatabaseBackupsPauseResponse) GetBackupsPaused() HandlersBackupsPausedVerdict`

GetBackupsPaused returns the BackupsPaused field if non-nil, zero value otherwise.

### GetBackupsPausedOk

`func (o *HandlersDatabaseBackupsPauseResponse) GetBackupsPausedOk() (*HandlersBackupsPausedVerdict, bool)`

GetBackupsPausedOk returns a tuple with the BackupsPaused field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupsPaused

`func (o *HandlersDatabaseBackupsPauseResponse) SetBackupsPaused(v HandlersBackupsPausedVerdict)`

SetBackupsPaused sets BackupsPaused field to given value.

### HasBackupsPaused

`func (o *HandlersDatabaseBackupsPauseResponse) HasBackupsPaused() bool`

HasBackupsPaused returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


