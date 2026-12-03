# HandlersAdminCloudflareCapacityResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **string** |  | [optional] 
**DnsRecords** | Pointer to [**EngineportsPlatformCapacityCount**](EngineportsPlatformCapacityCount.md) |  | [optional] 
**DnsRecordsStatus** | Pointer to **string** |  | [optional] 
**ReadAt** | Pointer to **string** |  | [optional] 
**Tunnels** | Pointer to [**EngineportsPlatformCapacityCount**](EngineportsPlatformCapacityCount.md) |  | [optional] 
**TunnelsStatus** | Pointer to **string** |  | [optional] 
**Warnings** | Pointer to **[]string** |  | [optional] 

## Methods

### NewHandlersAdminCloudflareCapacityResponse

`func NewHandlersAdminCloudflareCapacityResponse() *HandlersAdminCloudflareCapacityResponse`

NewHandlersAdminCloudflareCapacityResponse instantiates a new HandlersAdminCloudflareCapacityResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersAdminCloudflareCapacityResponseWithDefaults

`func NewHandlersAdminCloudflareCapacityResponseWithDefaults() *HandlersAdminCloudflareCapacityResponse`

NewHandlersAdminCloudflareCapacityResponseWithDefaults instantiates a new HandlersAdminCloudflareCapacityResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *HandlersAdminCloudflareCapacityResponse) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *HandlersAdminCloudflareCapacityResponse) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *HandlersAdminCloudflareCapacityResponse) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *HandlersAdminCloudflareCapacityResponse) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### GetDnsRecords

`func (o *HandlersAdminCloudflareCapacityResponse) GetDnsRecords() EngineportsPlatformCapacityCount`

GetDnsRecords returns the DnsRecords field if non-nil, zero value otherwise.

### GetDnsRecordsOk

`func (o *HandlersAdminCloudflareCapacityResponse) GetDnsRecordsOk() (*EngineportsPlatformCapacityCount, bool)`

GetDnsRecordsOk returns a tuple with the DnsRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsRecords

`func (o *HandlersAdminCloudflareCapacityResponse) SetDnsRecords(v EngineportsPlatformCapacityCount)`

SetDnsRecords sets DnsRecords field to given value.

### HasDnsRecords

`func (o *HandlersAdminCloudflareCapacityResponse) HasDnsRecords() bool`

HasDnsRecords returns a boolean if a field has been set.

### GetDnsRecordsStatus

`func (o *HandlersAdminCloudflareCapacityResponse) GetDnsRecordsStatus() string`

GetDnsRecordsStatus returns the DnsRecordsStatus field if non-nil, zero value otherwise.

### GetDnsRecordsStatusOk

`func (o *HandlersAdminCloudflareCapacityResponse) GetDnsRecordsStatusOk() (*string, bool)`

GetDnsRecordsStatusOk returns a tuple with the DnsRecordsStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsRecordsStatus

`func (o *HandlersAdminCloudflareCapacityResponse) SetDnsRecordsStatus(v string)`

SetDnsRecordsStatus sets DnsRecordsStatus field to given value.

### HasDnsRecordsStatus

`func (o *HandlersAdminCloudflareCapacityResponse) HasDnsRecordsStatus() bool`

HasDnsRecordsStatus returns a boolean if a field has been set.

### GetReadAt

`func (o *HandlersAdminCloudflareCapacityResponse) GetReadAt() string`

GetReadAt returns the ReadAt field if non-nil, zero value otherwise.

### GetReadAtOk

`func (o *HandlersAdminCloudflareCapacityResponse) GetReadAtOk() (*string, bool)`

GetReadAtOk returns a tuple with the ReadAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadAt

`func (o *HandlersAdminCloudflareCapacityResponse) SetReadAt(v string)`

SetReadAt sets ReadAt field to given value.

### HasReadAt

`func (o *HandlersAdminCloudflareCapacityResponse) HasReadAt() bool`

HasReadAt returns a boolean if a field has been set.

### GetTunnels

`func (o *HandlersAdminCloudflareCapacityResponse) GetTunnels() EngineportsPlatformCapacityCount`

GetTunnels returns the Tunnels field if non-nil, zero value otherwise.

### GetTunnelsOk

`func (o *HandlersAdminCloudflareCapacityResponse) GetTunnelsOk() (*EngineportsPlatformCapacityCount, bool)`

GetTunnelsOk returns a tuple with the Tunnels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnels

`func (o *HandlersAdminCloudflareCapacityResponse) SetTunnels(v EngineportsPlatformCapacityCount)`

SetTunnels sets Tunnels field to given value.

### HasTunnels

`func (o *HandlersAdminCloudflareCapacityResponse) HasTunnels() bool`

HasTunnels returns a boolean if a field has been set.

### GetTunnelsStatus

`func (o *HandlersAdminCloudflareCapacityResponse) GetTunnelsStatus() string`

GetTunnelsStatus returns the TunnelsStatus field if non-nil, zero value otherwise.

### GetTunnelsStatusOk

`func (o *HandlersAdminCloudflareCapacityResponse) GetTunnelsStatusOk() (*string, bool)`

GetTunnelsStatusOk returns a tuple with the TunnelsStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnelsStatus

`func (o *HandlersAdminCloudflareCapacityResponse) SetTunnelsStatus(v string)`

SetTunnelsStatus sets TunnelsStatus field to given value.

### HasTunnelsStatus

`func (o *HandlersAdminCloudflareCapacityResponse) HasTunnelsStatus() bool`

HasTunnelsStatus returns a boolean if a field has been set.

### GetWarnings

`func (o *HandlersAdminCloudflareCapacityResponse) GetWarnings() []string`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *HandlersAdminCloudflareCapacityResponse) GetWarningsOk() (*[]string, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *HandlersAdminCloudflareCapacityResponse) SetWarnings(v []string)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *HandlersAdminCloudflareCapacityResponse) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


