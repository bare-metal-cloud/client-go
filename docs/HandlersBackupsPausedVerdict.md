# HandlersBackupsPausedVerdict

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**By** | Pointer to **int32** | By is the id of the user who paused backups. A repeat pause keeps the FIRST pauser. | [optional] 
**ByName** | Pointer to **string** | ByName is that user&#39;s display name, resolved at read time; empty when the user is gone. | [optional] 
**At** | Pointer to **time.Time** | At is when the pause was set. | [optional] 

## Methods

### NewHandlersBackupsPausedVerdict

`func NewHandlersBackupsPausedVerdict() *HandlersBackupsPausedVerdict`

NewHandlersBackupsPausedVerdict instantiates a new HandlersBackupsPausedVerdict object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersBackupsPausedVerdictWithDefaults

`func NewHandlersBackupsPausedVerdictWithDefaults() *HandlersBackupsPausedVerdict`

NewHandlersBackupsPausedVerdictWithDefaults instantiates a new HandlersBackupsPausedVerdict object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBy

`func (o *HandlersBackupsPausedVerdict) GetBy() int32`

GetBy returns the By field if non-nil, zero value otherwise.

### GetByOk

`func (o *HandlersBackupsPausedVerdict) GetByOk() (*int32, bool)`

GetByOk returns a tuple with the By field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBy

`func (o *HandlersBackupsPausedVerdict) SetBy(v int32)`

SetBy sets By field to given value.

### HasBy

`func (o *HandlersBackupsPausedVerdict) HasBy() bool`

HasBy returns a boolean if a field has been set.

### GetByName

`func (o *HandlersBackupsPausedVerdict) GetByName() string`

GetByName returns the ByName field if non-nil, zero value otherwise.

### GetByNameOk

`func (o *HandlersBackupsPausedVerdict) GetByNameOk() (*string, bool)`

GetByNameOk returns a tuple with the ByName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetByName

`func (o *HandlersBackupsPausedVerdict) SetByName(v string)`

SetByName sets ByName field to given value.

### HasByName

`func (o *HandlersBackupsPausedVerdict) HasByName() bool`

HasByName returns a boolean if a field has been set.

### GetAt

`func (o *HandlersBackupsPausedVerdict) GetAt() time.Time`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *HandlersBackupsPausedVerdict) GetAtOk() (*time.Time, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *HandlersBackupsPausedVerdict) SetAt(v time.Time)`

SetAt sets At field to given value.

### HasAt

`func (o *HandlersBackupsPausedVerdict) HasAt() bool`

HasAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


