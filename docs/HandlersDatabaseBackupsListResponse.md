# HandlersDatabaseBackupsListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Backups** | Pointer to [**[]HandlersDatabaseBackupView**](HandlersDatabaseBackupView.md) | Backups is the row list: an empty LIST when the database has no backups (the empty law), never null. | [optional] 
**Forecast** | Pointer to [**HandlersDatabaseForecastInfo**](HandlersDatabaseForecastInfo.md) | Forecast is the consumption estimate the retention implies (BAR-17452). Basis \&quot;none\&quot; (no listed backup carries a size yet) answers per_day and zeroes for the two estimates — the console says \&quot;after the first backup\&quot;. | [optional] 
**Retention** | Pointer to [**HandlersDatabaseRetentionInfo**](HandlersDatabaseRetentionInfo.md) | Retention is this database&#39;s retention block (BAR-17452): the preset word, its window in days, and whether the word is the platform default or the customer&#39;s own pick. | [optional] 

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

### GetForecast

`func (o *HandlersDatabaseBackupsListResponse) GetForecast() HandlersDatabaseForecastInfo`

GetForecast returns the Forecast field if non-nil, zero value otherwise.

### GetForecastOk

`func (o *HandlersDatabaseBackupsListResponse) GetForecastOk() (*HandlersDatabaseForecastInfo, bool)`

GetForecastOk returns a tuple with the Forecast field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForecast

`func (o *HandlersDatabaseBackupsListResponse) SetForecast(v HandlersDatabaseForecastInfo)`

SetForecast sets Forecast field to given value.

### HasForecast

`func (o *HandlersDatabaseBackupsListResponse) HasForecast() bool`

HasForecast returns a boolean if a field has been set.

### GetRetention

`func (o *HandlersDatabaseBackupsListResponse) GetRetention() HandlersDatabaseRetentionInfo`

GetRetention returns the Retention field if non-nil, zero value otherwise.

### GetRetentionOk

`func (o *HandlersDatabaseBackupsListResponse) GetRetentionOk() (*HandlersDatabaseRetentionInfo, bool)`

GetRetentionOk returns a tuple with the Retention field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetention

`func (o *HandlersDatabaseBackupsListResponse) SetRetention(v HandlersDatabaseRetentionInfo)`

SetRetention sets Retention field to given value.

### HasRetention

`func (o *HandlersDatabaseBackupsListResponse) HasRetention() bool`

HasRetention returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


