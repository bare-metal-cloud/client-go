# HandlersDatabaseDashboardResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Available** | Pointer to **bool** |  | [optional] 
**Dashboard** | Pointer to [**EngineportsRedisDashboard**](EngineportsRedisDashboard.md) |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersDatabaseDashboardResponse

`func NewHandlersDatabaseDashboardResponse() *HandlersDatabaseDashboardResponse`

NewHandlersDatabaseDashboardResponse instantiates a new HandlersDatabaseDashboardResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseDashboardResponseWithDefaults

`func NewHandlersDatabaseDashboardResponseWithDefaults() *HandlersDatabaseDashboardResponse`

NewHandlersDatabaseDashboardResponseWithDefaults instantiates a new HandlersDatabaseDashboardResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailable

`func (o *HandlersDatabaseDashboardResponse) GetAvailable() bool`

GetAvailable returns the Available field if non-nil, zero value otherwise.

### GetAvailableOk

`func (o *HandlersDatabaseDashboardResponse) GetAvailableOk() (*bool, bool)`

GetAvailableOk returns a tuple with the Available field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailable

`func (o *HandlersDatabaseDashboardResponse) SetAvailable(v bool)`

SetAvailable sets Available field to given value.

### HasAvailable

`func (o *HandlersDatabaseDashboardResponse) HasAvailable() bool`

HasAvailable returns a boolean if a field has been set.

### GetDashboard

`func (o *HandlersDatabaseDashboardResponse) GetDashboard() EngineportsRedisDashboard`

GetDashboard returns the Dashboard field if non-nil, zero value otherwise.

### GetDashboardOk

`func (o *HandlersDatabaseDashboardResponse) GetDashboardOk() (*EngineportsRedisDashboard, bool)`

GetDashboardOk returns a tuple with the Dashboard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboard

`func (o *HandlersDatabaseDashboardResponse) SetDashboard(v EngineportsRedisDashboard)`

SetDashboard sets Dashboard field to given value.

### HasDashboard

`func (o *HandlersDatabaseDashboardResponse) HasDashboard() bool`

HasDashboard returns a boolean if a field has been set.

### GetReason

`func (o *HandlersDatabaseDashboardResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *HandlersDatabaseDashboardResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *HandlersDatabaseDashboardResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *HandlersDatabaseDashboardResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


