# HandlersUpgradeDatabaseRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NoBackupConfirmed** | Pointer to **bool** | NoBackupConfirmed is the checkbox (BAR-12284): the customer&#39;s recorded acceptance that this upgrade runs WITHOUT the pre-upgrade safety backup — lawful only when the database has no durability destination (the API never mints it; with a destination the engine ignores it and the safety copy runs). The worker records it on the upgrade job row with actor and time; the install record is never touched. | [optional] 
**TargetVersion** | Pointer to **string** | TargetVersion is optional — empty upgrades to the catalog&#39;s latest. | [optional] 

## Methods

### NewHandlersUpgradeDatabaseRequest

`func NewHandlersUpgradeDatabaseRequest() *HandlersUpgradeDatabaseRequest`

NewHandlersUpgradeDatabaseRequest instantiates a new HandlersUpgradeDatabaseRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersUpgradeDatabaseRequestWithDefaults

`func NewHandlersUpgradeDatabaseRequestWithDefaults() *HandlersUpgradeDatabaseRequest`

NewHandlersUpgradeDatabaseRequestWithDefaults instantiates a new HandlersUpgradeDatabaseRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNoBackupConfirmed

`func (o *HandlersUpgradeDatabaseRequest) GetNoBackupConfirmed() bool`

GetNoBackupConfirmed returns the NoBackupConfirmed field if non-nil, zero value otherwise.

### GetNoBackupConfirmedOk

`func (o *HandlersUpgradeDatabaseRequest) GetNoBackupConfirmedOk() (*bool, bool)`

GetNoBackupConfirmedOk returns a tuple with the NoBackupConfirmed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNoBackupConfirmed

`func (o *HandlersUpgradeDatabaseRequest) SetNoBackupConfirmed(v bool)`

SetNoBackupConfirmed sets NoBackupConfirmed field to given value.

### HasNoBackupConfirmed

`func (o *HandlersUpgradeDatabaseRequest) HasNoBackupConfirmed() bool`

HasNoBackupConfirmed returns a boolean if a field has been set.

### GetTargetVersion

`func (o *HandlersUpgradeDatabaseRequest) GetTargetVersion() string`

GetTargetVersion returns the TargetVersion field if non-nil, zero value otherwise.

### GetTargetVersionOk

`func (o *HandlersUpgradeDatabaseRequest) GetTargetVersionOk() (*string, bool)`

GetTargetVersionOk returns a tuple with the TargetVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetVersion

`func (o *HandlersUpgradeDatabaseRequest) SetTargetVersion(v string)`

SetTargetVersion sets TargetVersion field to given value.

### HasTargetVersion

`func (o *HandlersUpgradeDatabaseRequest) HasTargetVersion() bool`

HasTargetVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


