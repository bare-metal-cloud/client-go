# HandlersSetDatabaseDurabilityRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupBucketName** | Pointer to **string** |  | [optional] 
**BackupRetention** | Pointer to **string** | BackupRetention is the per-database retention preset (BAR-17452): \&quot;14d\&quot; (the default) or \&quot;90d\&quot;. A call carrying ONLY this word changes only that — it does not turn backups on. | [optional] 
**BackupSchedule** | Pointer to **string** |  | [optional] 
**S3ConnectionId** | Pointer to **int32** |  | [optional] 

## Methods

### NewHandlersSetDatabaseDurabilityRequest

`func NewHandlersSetDatabaseDurabilityRequest() *HandlersSetDatabaseDurabilityRequest`

NewHandlersSetDatabaseDurabilityRequest instantiates a new HandlersSetDatabaseDurabilityRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersSetDatabaseDurabilityRequestWithDefaults

`func NewHandlersSetDatabaseDurabilityRequestWithDefaults() *HandlersSetDatabaseDurabilityRequest`

NewHandlersSetDatabaseDurabilityRequestWithDefaults instantiates a new HandlersSetDatabaseDurabilityRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupBucketName

`func (o *HandlersSetDatabaseDurabilityRequest) GetBackupBucketName() string`

GetBackupBucketName returns the BackupBucketName field if non-nil, zero value otherwise.

### GetBackupBucketNameOk

`func (o *HandlersSetDatabaseDurabilityRequest) GetBackupBucketNameOk() (*string, bool)`

GetBackupBucketNameOk returns a tuple with the BackupBucketName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupBucketName

`func (o *HandlersSetDatabaseDurabilityRequest) SetBackupBucketName(v string)`

SetBackupBucketName sets BackupBucketName field to given value.

### HasBackupBucketName

`func (o *HandlersSetDatabaseDurabilityRequest) HasBackupBucketName() bool`

HasBackupBucketName returns a boolean if a field has been set.

### GetBackupRetention

`func (o *HandlersSetDatabaseDurabilityRequest) GetBackupRetention() string`

GetBackupRetention returns the BackupRetention field if non-nil, zero value otherwise.

### GetBackupRetentionOk

`func (o *HandlersSetDatabaseDurabilityRequest) GetBackupRetentionOk() (*string, bool)`

GetBackupRetentionOk returns a tuple with the BackupRetention field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupRetention

`func (o *HandlersSetDatabaseDurabilityRequest) SetBackupRetention(v string)`

SetBackupRetention sets BackupRetention field to given value.

### HasBackupRetention

`func (o *HandlersSetDatabaseDurabilityRequest) HasBackupRetention() bool`

HasBackupRetention returns a boolean if a field has been set.

### GetBackupSchedule

`func (o *HandlersSetDatabaseDurabilityRequest) GetBackupSchedule() string`

GetBackupSchedule returns the BackupSchedule field if non-nil, zero value otherwise.

### GetBackupScheduleOk

`func (o *HandlersSetDatabaseDurabilityRequest) GetBackupScheduleOk() (*string, bool)`

GetBackupScheduleOk returns a tuple with the BackupSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupSchedule

`func (o *HandlersSetDatabaseDurabilityRequest) SetBackupSchedule(v string)`

SetBackupSchedule sets BackupSchedule field to given value.

### HasBackupSchedule

`func (o *HandlersSetDatabaseDurabilityRequest) HasBackupSchedule() bool`

HasBackupSchedule returns a boolean if a field has been set.

### GetS3ConnectionId

`func (o *HandlersSetDatabaseDurabilityRequest) GetS3ConnectionId() int32`

GetS3ConnectionId returns the S3ConnectionId field if non-nil, zero value otherwise.

### GetS3ConnectionIdOk

`func (o *HandlersSetDatabaseDurabilityRequest) GetS3ConnectionIdOk() (*int32, bool)`

GetS3ConnectionIdOk returns a tuple with the S3ConnectionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetS3ConnectionId

`func (o *HandlersSetDatabaseDurabilityRequest) SetS3ConnectionId(v int32)`

SetS3ConnectionId sets S3ConnectionId field to given value.

### HasS3ConnectionId

`func (o *HandlersSetDatabaseDurabilityRequest) HasS3ConnectionId() bool`

HasS3ConnectionId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


