# HandlersAbuseQueueSummaryResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Checks** | Pointer to [**HandlersAbuseChecksState**](HandlersAbuseChecksState.md) |  | [optional] 
**OpenCount** | Pointer to **int32** |  | [optional] 
**SuspendedAddresses** | Pointer to **int32** |  | [optional] 
**SuspendedOrgs** | Pointer to **int32** |  | [optional] 

## Methods

### NewHandlersAbuseQueueSummaryResponse

`func NewHandlersAbuseQueueSummaryResponse() *HandlersAbuseQueueSummaryResponse`

NewHandlersAbuseQueueSummaryResponse instantiates a new HandlersAbuseQueueSummaryResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersAbuseQueueSummaryResponseWithDefaults

`func NewHandlersAbuseQueueSummaryResponseWithDefaults() *HandlersAbuseQueueSummaryResponse`

NewHandlersAbuseQueueSummaryResponseWithDefaults instantiates a new HandlersAbuseQueueSummaryResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChecks

`func (o *HandlersAbuseQueueSummaryResponse) GetChecks() HandlersAbuseChecksState`

GetChecks returns the Checks field if non-nil, zero value otherwise.

### GetChecksOk

`func (o *HandlersAbuseQueueSummaryResponse) GetChecksOk() (*HandlersAbuseChecksState, bool)`

GetChecksOk returns a tuple with the Checks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChecks

`func (o *HandlersAbuseQueueSummaryResponse) SetChecks(v HandlersAbuseChecksState)`

SetChecks sets Checks field to given value.

### HasChecks

`func (o *HandlersAbuseQueueSummaryResponse) HasChecks() bool`

HasChecks returns a boolean if a field has been set.

### GetOpenCount

`func (o *HandlersAbuseQueueSummaryResponse) GetOpenCount() int32`

GetOpenCount returns the OpenCount field if non-nil, zero value otherwise.

### GetOpenCountOk

`func (o *HandlersAbuseQueueSummaryResponse) GetOpenCountOk() (*int32, bool)`

GetOpenCountOk returns a tuple with the OpenCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpenCount

`func (o *HandlersAbuseQueueSummaryResponse) SetOpenCount(v int32)`

SetOpenCount sets OpenCount field to given value.

### HasOpenCount

`func (o *HandlersAbuseQueueSummaryResponse) HasOpenCount() bool`

HasOpenCount returns a boolean if a field has been set.

### GetSuspendedAddresses

`func (o *HandlersAbuseQueueSummaryResponse) GetSuspendedAddresses() int32`

GetSuspendedAddresses returns the SuspendedAddresses field if non-nil, zero value otherwise.

### GetSuspendedAddressesOk

`func (o *HandlersAbuseQueueSummaryResponse) GetSuspendedAddressesOk() (*int32, bool)`

GetSuspendedAddressesOk returns a tuple with the SuspendedAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuspendedAddresses

`func (o *HandlersAbuseQueueSummaryResponse) SetSuspendedAddresses(v int32)`

SetSuspendedAddresses sets SuspendedAddresses field to given value.

### HasSuspendedAddresses

`func (o *HandlersAbuseQueueSummaryResponse) HasSuspendedAddresses() bool`

HasSuspendedAddresses returns a boolean if a field has been set.

### GetSuspendedOrgs

`func (o *HandlersAbuseQueueSummaryResponse) GetSuspendedOrgs() int32`

GetSuspendedOrgs returns the SuspendedOrgs field if non-nil, zero value otherwise.

### GetSuspendedOrgsOk

`func (o *HandlersAbuseQueueSummaryResponse) GetSuspendedOrgsOk() (*int32, bool)`

GetSuspendedOrgsOk returns a tuple with the SuspendedOrgs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuspendedOrgs

`func (o *HandlersAbuseQueueSummaryResponse) SetSuspendedOrgs(v int32)`

SetSuspendedOrgs sets SuspendedOrgs field to given value.

### HasSuspendedOrgs

`func (o *HandlersAbuseQueueSummaryResponse) HasSuspendedOrgs() bool`

HasSuspendedOrgs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


