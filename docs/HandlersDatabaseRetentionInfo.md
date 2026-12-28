# HandlersDatabaseRetentionInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Days** | Pointer to **int32** | Days is the preset&#39;s window (14 or 90; a word outside the platform&#39;s two carries 0 — the estimates then stay 0). | [optional] 
**Preset** | Pointer to **string** | Preset is the retention word the durability compile lands. | [optional] 
**Source** | Pointer to **string** | Source is \&quot;default\&quot; until the customer picks, then \&quot;set\&quot;. | [optional] 

## Methods

### NewHandlersDatabaseRetentionInfo

`func NewHandlersDatabaseRetentionInfo() *HandlersDatabaseRetentionInfo`

NewHandlersDatabaseRetentionInfo instantiates a new HandlersDatabaseRetentionInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseRetentionInfoWithDefaults

`func NewHandlersDatabaseRetentionInfoWithDefaults() *HandlersDatabaseRetentionInfo`

NewHandlersDatabaseRetentionInfoWithDefaults instantiates a new HandlersDatabaseRetentionInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDays

`func (o *HandlersDatabaseRetentionInfo) GetDays() int32`

GetDays returns the Days field if non-nil, zero value otherwise.

### GetDaysOk

`func (o *HandlersDatabaseRetentionInfo) GetDaysOk() (*int32, bool)`

GetDaysOk returns a tuple with the Days field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDays

`func (o *HandlersDatabaseRetentionInfo) SetDays(v int32)`

SetDays sets Days field to given value.

### HasDays

`func (o *HandlersDatabaseRetentionInfo) HasDays() bool`

HasDays returns a boolean if a field has been set.

### GetPreset

`func (o *HandlersDatabaseRetentionInfo) GetPreset() string`

GetPreset returns the Preset field if non-nil, zero value otherwise.

### GetPresetOk

`func (o *HandlersDatabaseRetentionInfo) GetPresetOk() (*string, bool)`

GetPresetOk returns a tuple with the Preset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreset

`func (o *HandlersDatabaseRetentionInfo) SetPreset(v string)`

SetPreset sets Preset field to given value.

### HasPreset

`func (o *HandlersDatabaseRetentionInfo) HasPreset() bool`

HasPreset returns a boolean if a field has been set.

### GetSource

`func (o *HandlersDatabaseRetentionInfo) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *HandlersDatabaseRetentionInfo) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *HandlersDatabaseRetentionInfo) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *HandlersDatabaseRetentionInfo) HasSource() bool`

HasSource returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


