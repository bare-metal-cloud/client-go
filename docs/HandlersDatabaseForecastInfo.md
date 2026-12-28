# HandlersDatabaseForecastInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Basis** | Pointer to **string** | Basis is \&quot;measured\&quot; when at least one listed backup carries a size, else \&quot;none\&quot; — the estimates are then 0 and the console says \&quot;after the first backup\&quot;. | [optional] 
**BytesEstimate** | Pointer to **int64** | BytesEstimate is kept_estimate × the mean size_bytes of the listed backups, rounded (0 when basis is none). | [optional] 
**KeptEstimate** | Pointer to **int32** | KeptEstimate is per_day × days, rounded (0 when basis is none). | [optional] 
**PerDay** | Pointer to **float32** | PerDay is backups per day from the schedule (hourly 24, daily 1, weekly 1/7; the daily fallback matches the schedule compile&#39;s own default). | [optional] 

## Methods

### NewHandlersDatabaseForecastInfo

`func NewHandlersDatabaseForecastInfo() *HandlersDatabaseForecastInfo`

NewHandlersDatabaseForecastInfo instantiates a new HandlersDatabaseForecastInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseForecastInfoWithDefaults

`func NewHandlersDatabaseForecastInfoWithDefaults() *HandlersDatabaseForecastInfo`

NewHandlersDatabaseForecastInfoWithDefaults instantiates a new HandlersDatabaseForecastInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBasis

`func (o *HandlersDatabaseForecastInfo) GetBasis() string`

GetBasis returns the Basis field if non-nil, zero value otherwise.

### GetBasisOk

`func (o *HandlersDatabaseForecastInfo) GetBasisOk() (*string, bool)`

GetBasisOk returns a tuple with the Basis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasis

`func (o *HandlersDatabaseForecastInfo) SetBasis(v string)`

SetBasis sets Basis field to given value.

### HasBasis

`func (o *HandlersDatabaseForecastInfo) HasBasis() bool`

HasBasis returns a boolean if a field has been set.

### GetBytesEstimate

`func (o *HandlersDatabaseForecastInfo) GetBytesEstimate() int64`

GetBytesEstimate returns the BytesEstimate field if non-nil, zero value otherwise.

### GetBytesEstimateOk

`func (o *HandlersDatabaseForecastInfo) GetBytesEstimateOk() (*int64, bool)`

GetBytesEstimateOk returns a tuple with the BytesEstimate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBytesEstimate

`func (o *HandlersDatabaseForecastInfo) SetBytesEstimate(v int64)`

SetBytesEstimate sets BytesEstimate field to given value.

### HasBytesEstimate

`func (o *HandlersDatabaseForecastInfo) HasBytesEstimate() bool`

HasBytesEstimate returns a boolean if a field has been set.

### GetKeptEstimate

`func (o *HandlersDatabaseForecastInfo) GetKeptEstimate() int32`

GetKeptEstimate returns the KeptEstimate field if non-nil, zero value otherwise.

### GetKeptEstimateOk

`func (o *HandlersDatabaseForecastInfo) GetKeptEstimateOk() (*int32, bool)`

GetKeptEstimateOk returns a tuple with the KeptEstimate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeptEstimate

`func (o *HandlersDatabaseForecastInfo) SetKeptEstimate(v int32)`

SetKeptEstimate sets KeptEstimate field to given value.

### HasKeptEstimate

`func (o *HandlersDatabaseForecastInfo) HasKeptEstimate() bool`

HasKeptEstimate returns a boolean if a field has been set.

### GetPerDay

`func (o *HandlersDatabaseForecastInfo) GetPerDay() float32`

GetPerDay returns the PerDay field if non-nil, zero value otherwise.

### GetPerDayOk

`func (o *HandlersDatabaseForecastInfo) GetPerDayOk() (*float32, bool)`

GetPerDayOk returns a tuple with the PerDay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerDay

`func (o *HandlersDatabaseForecastInfo) SetPerDay(v float32)`

SetPerDay sets PerDay field to given value.

### HasPerDay

`func (o *HandlersDatabaseForecastInfo) HasPerDay() bool`

HasPerDay returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


