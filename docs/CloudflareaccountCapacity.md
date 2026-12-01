# CloudflareaccountCapacity

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **string** |  | [optional] 
**DnsRecords** | Pointer to [**CloudflareaccountCapacityCount**](CloudflareaccountCapacityCount.md) |  | [optional] 
**ReadAt** | Pointer to **string** |  | [optional] 
**Tunnels** | Pointer to [**CloudflareaccountCapacityCount**](CloudflareaccountCapacityCount.md) |  | [optional] 
**Warnings** | Pointer to **[]string** |  | [optional] 

## Methods

### NewCloudflareaccountCapacity

`func NewCloudflareaccountCapacity() *CloudflareaccountCapacity`

NewCloudflareaccountCapacity instantiates a new CloudflareaccountCapacity object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudflareaccountCapacityWithDefaults

`func NewCloudflareaccountCapacityWithDefaults() *CloudflareaccountCapacity`

NewCloudflareaccountCapacityWithDefaults instantiates a new CloudflareaccountCapacity object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *CloudflareaccountCapacity) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *CloudflareaccountCapacity) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *CloudflareaccountCapacity) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *CloudflareaccountCapacity) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### GetDnsRecords

`func (o *CloudflareaccountCapacity) GetDnsRecords() CloudflareaccountCapacityCount`

GetDnsRecords returns the DnsRecords field if non-nil, zero value otherwise.

### GetDnsRecordsOk

`func (o *CloudflareaccountCapacity) GetDnsRecordsOk() (*CloudflareaccountCapacityCount, bool)`

GetDnsRecordsOk returns a tuple with the DnsRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsRecords

`func (o *CloudflareaccountCapacity) SetDnsRecords(v CloudflareaccountCapacityCount)`

SetDnsRecords sets DnsRecords field to given value.

### HasDnsRecords

`func (o *CloudflareaccountCapacity) HasDnsRecords() bool`

HasDnsRecords returns a boolean if a field has been set.

### GetReadAt

`func (o *CloudflareaccountCapacity) GetReadAt() string`

GetReadAt returns the ReadAt field if non-nil, zero value otherwise.

### GetReadAtOk

`func (o *CloudflareaccountCapacity) GetReadAtOk() (*string, bool)`

GetReadAtOk returns a tuple with the ReadAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadAt

`func (o *CloudflareaccountCapacity) SetReadAt(v string)`

SetReadAt sets ReadAt field to given value.

### HasReadAt

`func (o *CloudflareaccountCapacity) HasReadAt() bool`

HasReadAt returns a boolean if a field has been set.

### GetTunnels

`func (o *CloudflareaccountCapacity) GetTunnels() CloudflareaccountCapacityCount`

GetTunnels returns the Tunnels field if non-nil, zero value otherwise.

### GetTunnelsOk

`func (o *CloudflareaccountCapacity) GetTunnelsOk() (*CloudflareaccountCapacityCount, bool)`

GetTunnelsOk returns a tuple with the Tunnels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnels

`func (o *CloudflareaccountCapacity) SetTunnels(v CloudflareaccountCapacityCount)`

SetTunnels sets Tunnels field to given value.

### HasTunnels

`func (o *CloudflareaccountCapacity) HasTunnels() bool`

HasTunnels returns a boolean if a field has been set.

### GetWarnings

`func (o *CloudflareaccountCapacity) GetWarnings() []string`

GetWarnings returns the Warnings field if non-nil, zero value otherwise.

### GetWarningsOk

`func (o *CloudflareaccountCapacity) GetWarningsOk() (*[]string, bool)`

GetWarningsOk returns a tuple with the Warnings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarnings

`func (o *CloudflareaccountCapacity) SetWarnings(v []string)`

SetWarnings sets Warnings field to given value.

### HasWarnings

`func (o *CloudflareaccountCapacity) HasWarnings() bool`

HasWarnings returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


