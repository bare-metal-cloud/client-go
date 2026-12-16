# HandlersDatabaseBackupsListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Backups** | Pointer to [**[]HandlersDatabaseBackupView**](HandlersDatabaseBackupView.md) | Backups is the row list: an empty LIST when the database has no backups (the empty law), never null. | [optional] 

## Methods

### NewHandlersDatabaseBackupsListResponse

`func NewHandlersDatabaseBackupsListResponse() *HandlersDatabaseBackupsListResponse`

NewHandlersDatabaseBackupsListResponse instantiates a new HandlersDatabaseBackupsListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseBackupsListResponseWithDefaults

`func NewHandlersDatabaseBackupsListResponseWithDefaults() *HandlersDatabaseBackupsListResponse`

NewHandlersDatabaseBackupsListResponseWithDefaults instantiates a new HandlersDatabaseBackupsListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackups

`func (o *HandlersDatabaseBackupsListResponse) GetBackups() []HandlersDatabaseBackupView`

GetBackups returns the Backups field if non-nil, zero value otherwise.

### GetBackupsOk

`func (o *HandlersDatabaseBackupsListResponse) GetBackupsOk() (*[]HandlersDatabaseBackupView, bool)`

GetBackupsOk returns a tuple with the Backups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackups

`func (o *HandlersDatabaseBackupsListResponse) SetBackups(v []HandlersDatabaseBackupView)`

SetBackups sets Backups field to given value.

### HasBackups

`func (o *HandlersDatabaseBackupsListResponse) HasBackups() bool`

HasBackups returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


