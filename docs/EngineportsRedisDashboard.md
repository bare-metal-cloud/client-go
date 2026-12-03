# EngineportsRedisDashboard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BlockedClients** | Pointer to **int32** |  | [optional] 
**ConnectedClients** | Pointer to **int32** | Connections. | [optional] 
**EvictedKeys** | Pointer to **int32** |  | [optional] 
**ExpiredKeys** | Pointer to **int32** |  | [optional] 
**ExpiringKeys** | Pointer to **int32** |  | [optional] 
**FragmentationRatio** | Pointer to **float32** |  | [optional] 
**HitRatePct** | Pointer to **float32** |  | [optional] 
**Keys** | Pointer to **int32** | Keyspace and expiration behavior. | [optional] 
**KeyspaceHits** | Pointer to **int32** |  | [optional] 
**KeyspaceMisses** | Pointer to **int32** |  | [optional] 
**MaxmemoryBytes** | Pointer to **int32** |  | [optional] 
**MaxmemoryPolicy** | Pointer to **string** |  | [optional] 
**OpsPerSec** | Pointer to **int32** | Memory and throughput. | [optional] 
**RedisVersion** | Pointer to **string** | Server facts. | [optional] 
**RejectedConnections** | Pointer to **int32** |  | [optional] 
**TotalConnectionsReceived** | Pointer to **int32** | TotalConnectionsReceived is connections accepted since start; RejectedConnections is maxclient/limit refusals. | [optional] 
**UptimeSeconds** | Pointer to **int32** |  | [optional] 
**UsedMemoryBytes** | Pointer to **int32** |  | [optional] 

## Methods

### NewEngineportsRedisDashboard

`func NewEngineportsRedisDashboard() *EngineportsRedisDashboard`

NewEngineportsRedisDashboard instantiates a new EngineportsRedisDashboard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEngineportsRedisDashboardWithDefaults

`func NewEngineportsRedisDashboardWithDefaults() *EngineportsRedisDashboard`

NewEngineportsRedisDashboardWithDefaults instantiates a new EngineportsRedisDashboard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBlockedClients

`func (o *EngineportsRedisDashboard) GetBlockedClients() int32`

GetBlockedClients returns the BlockedClients field if non-nil, zero value otherwise.

### GetBlockedClientsOk

`func (o *EngineportsRedisDashboard) GetBlockedClientsOk() (*int32, bool)`

GetBlockedClientsOk returns a tuple with the BlockedClients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedClients

`func (o *EngineportsRedisDashboard) SetBlockedClients(v int32)`

SetBlockedClients sets BlockedClients field to given value.

### HasBlockedClients

`func (o *EngineportsRedisDashboard) HasBlockedClients() bool`

HasBlockedClients returns a boolean if a field has been set.

### GetConnectedClients

`func (o *EngineportsRedisDashboard) GetConnectedClients() int32`

GetConnectedClients returns the ConnectedClients field if non-nil, zero value otherwise.

### GetConnectedClientsOk

`func (o *EngineportsRedisDashboard) GetConnectedClientsOk() (*int32, bool)`

GetConnectedClientsOk returns a tuple with the ConnectedClients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectedClients

`func (o *EngineportsRedisDashboard) SetConnectedClients(v int32)`

SetConnectedClients sets ConnectedClients field to given value.

### HasConnectedClients

`func (o *EngineportsRedisDashboard) HasConnectedClients() bool`

HasConnectedClients returns a boolean if a field has been set.

### GetEvictedKeys

`func (o *EngineportsRedisDashboard) GetEvictedKeys() int32`

GetEvictedKeys returns the EvictedKeys field if non-nil, zero value otherwise.

### GetEvictedKeysOk

`func (o *EngineportsRedisDashboard) GetEvictedKeysOk() (*int32, bool)`

GetEvictedKeysOk returns a tuple with the EvictedKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvictedKeys

`func (o *EngineportsRedisDashboard) SetEvictedKeys(v int32)`

SetEvictedKeys sets EvictedKeys field to given value.

### HasEvictedKeys

`func (o *EngineportsRedisDashboard) HasEvictedKeys() bool`

HasEvictedKeys returns a boolean if a field has been set.

### GetExpiredKeys

`func (o *EngineportsRedisDashboard) GetExpiredKeys() int32`

GetExpiredKeys returns the ExpiredKeys field if non-nil, zero value otherwise.

### GetExpiredKeysOk

`func (o *EngineportsRedisDashboard) GetExpiredKeysOk() (*int32, bool)`

GetExpiredKeysOk returns a tuple with the ExpiredKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiredKeys

`func (o *EngineportsRedisDashboard) SetExpiredKeys(v int32)`

SetExpiredKeys sets ExpiredKeys field to given value.

### HasExpiredKeys

`func (o *EngineportsRedisDashboard) HasExpiredKeys() bool`

HasExpiredKeys returns a boolean if a field has been set.

### GetExpiringKeys

`func (o *EngineportsRedisDashboard) GetExpiringKeys() int32`

GetExpiringKeys returns the ExpiringKeys field if non-nil, zero value otherwise.

### GetExpiringKeysOk

`func (o *EngineportsRedisDashboard) GetExpiringKeysOk() (*int32, bool)`

GetExpiringKeysOk returns a tuple with the ExpiringKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiringKeys

`func (o *EngineportsRedisDashboard) SetExpiringKeys(v int32)`

SetExpiringKeys sets ExpiringKeys field to given value.

### HasExpiringKeys

`func (o *EngineportsRedisDashboard) HasExpiringKeys() bool`

HasExpiringKeys returns a boolean if a field has been set.

### GetFragmentationRatio

`func (o *EngineportsRedisDashboard) GetFragmentationRatio() float32`

GetFragmentationRatio returns the FragmentationRatio field if non-nil, zero value otherwise.

### GetFragmentationRatioOk

`func (o *EngineportsRedisDashboard) GetFragmentationRatioOk() (*float32, bool)`

GetFragmentationRatioOk returns a tuple with the FragmentationRatio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFragmentationRatio

`func (o *EngineportsRedisDashboard) SetFragmentationRatio(v float32)`

SetFragmentationRatio sets FragmentationRatio field to given value.

### HasFragmentationRatio

`func (o *EngineportsRedisDashboard) HasFragmentationRatio() bool`

HasFragmentationRatio returns a boolean if a field has been set.

### GetHitRatePct

`func (o *EngineportsRedisDashboard) GetHitRatePct() float32`

GetHitRatePct returns the HitRatePct field if non-nil, zero value otherwise.

### GetHitRatePctOk

`func (o *EngineportsRedisDashboard) GetHitRatePctOk() (*float32, bool)`

GetHitRatePctOk returns a tuple with the HitRatePct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHitRatePct

`func (o *EngineportsRedisDashboard) SetHitRatePct(v float32)`

SetHitRatePct sets HitRatePct field to given value.

### HasHitRatePct

`func (o *EngineportsRedisDashboard) HasHitRatePct() bool`

HasHitRatePct returns a boolean if a field has been set.

### GetKeys

`func (o *EngineportsRedisDashboard) GetKeys() int32`

GetKeys returns the Keys field if non-nil, zero value otherwise.

### GetKeysOk

`func (o *EngineportsRedisDashboard) GetKeysOk() (*int32, bool)`

GetKeysOk returns a tuple with the Keys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeys

`func (o *EngineportsRedisDashboard) SetKeys(v int32)`

SetKeys sets Keys field to given value.

### HasKeys

`func (o *EngineportsRedisDashboard) HasKeys() bool`

HasKeys returns a boolean if a field has been set.

### GetKeyspaceHits

`func (o *EngineportsRedisDashboard) GetKeyspaceHits() int32`

GetKeyspaceHits returns the KeyspaceHits field if non-nil, zero value otherwise.

### GetKeyspaceHitsOk

`func (o *EngineportsRedisDashboard) GetKeyspaceHitsOk() (*int32, bool)`

GetKeyspaceHitsOk returns a tuple with the KeyspaceHits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyspaceHits

`func (o *EngineportsRedisDashboard) SetKeyspaceHits(v int32)`

SetKeyspaceHits sets KeyspaceHits field to given value.

### HasKeyspaceHits

`func (o *EngineportsRedisDashboard) HasKeyspaceHits() bool`

HasKeyspaceHits returns a boolean if a field has been set.

### GetKeyspaceMisses

`func (o *EngineportsRedisDashboard) GetKeyspaceMisses() int32`

GetKeyspaceMisses returns the KeyspaceMisses field if non-nil, zero value otherwise.

### GetKeyspaceMissesOk

`func (o *EngineportsRedisDashboard) GetKeyspaceMissesOk() (*int32, bool)`

GetKeyspaceMissesOk returns a tuple with the KeyspaceMisses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyspaceMisses

`func (o *EngineportsRedisDashboard) SetKeyspaceMisses(v int32)`

SetKeyspaceMisses sets KeyspaceMisses field to given value.

### HasKeyspaceMisses

`func (o *EngineportsRedisDashboard) HasKeyspaceMisses() bool`

HasKeyspaceMisses returns a boolean if a field has been set.

### GetMaxmemoryBytes

`func (o *EngineportsRedisDashboard) GetMaxmemoryBytes() int32`

GetMaxmemoryBytes returns the MaxmemoryBytes field if non-nil, zero value otherwise.

### GetMaxmemoryBytesOk

`func (o *EngineportsRedisDashboard) GetMaxmemoryBytesOk() (*int32, bool)`

GetMaxmemoryBytesOk returns a tuple with the MaxmemoryBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxmemoryBytes

`func (o *EngineportsRedisDashboard) SetMaxmemoryBytes(v int32)`

SetMaxmemoryBytes sets MaxmemoryBytes field to given value.

### HasMaxmemoryBytes

`func (o *EngineportsRedisDashboard) HasMaxmemoryBytes() bool`

HasMaxmemoryBytes returns a boolean if a field has been set.

### GetMaxmemoryPolicy

`func (o *EngineportsRedisDashboard) GetMaxmemoryPolicy() string`

GetMaxmemoryPolicy returns the MaxmemoryPolicy field if non-nil, zero value otherwise.

### GetMaxmemoryPolicyOk

`func (o *EngineportsRedisDashboard) GetMaxmemoryPolicyOk() (*string, bool)`

GetMaxmemoryPolicyOk returns a tuple with the MaxmemoryPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxmemoryPolicy

`func (o *EngineportsRedisDashboard) SetMaxmemoryPolicy(v string)`

SetMaxmemoryPolicy sets MaxmemoryPolicy field to given value.

### HasMaxmemoryPolicy

`func (o *EngineportsRedisDashboard) HasMaxmemoryPolicy() bool`

HasMaxmemoryPolicy returns a boolean if a field has been set.

### GetOpsPerSec

`func (o *EngineportsRedisDashboard) GetOpsPerSec() int32`

GetOpsPerSec returns the OpsPerSec field if non-nil, zero value otherwise.

### GetOpsPerSecOk

`func (o *EngineportsRedisDashboard) GetOpsPerSecOk() (*int32, bool)`

GetOpsPerSecOk returns a tuple with the OpsPerSec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpsPerSec

`func (o *EngineportsRedisDashboard) SetOpsPerSec(v int32)`

SetOpsPerSec sets OpsPerSec field to given value.

### HasOpsPerSec

`func (o *EngineportsRedisDashboard) HasOpsPerSec() bool`

HasOpsPerSec returns a boolean if a field has been set.

### GetRedisVersion

`func (o *EngineportsRedisDashboard) GetRedisVersion() string`

GetRedisVersion returns the RedisVersion field if non-nil, zero value otherwise.

### GetRedisVersionOk

`func (o *EngineportsRedisDashboard) GetRedisVersionOk() (*string, bool)`

GetRedisVersionOk returns a tuple with the RedisVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedisVersion

`func (o *EngineportsRedisDashboard) SetRedisVersion(v string)`

SetRedisVersion sets RedisVersion field to given value.

### HasRedisVersion

`func (o *EngineportsRedisDashboard) HasRedisVersion() bool`

HasRedisVersion returns a boolean if a field has been set.

### GetRejectedConnections

`func (o *EngineportsRedisDashboard) GetRejectedConnections() int32`

GetRejectedConnections returns the RejectedConnections field if non-nil, zero value otherwise.

### GetRejectedConnectionsOk

`func (o *EngineportsRedisDashboard) GetRejectedConnectionsOk() (*int32, bool)`

GetRejectedConnectionsOk returns a tuple with the RejectedConnections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectedConnections

`func (o *EngineportsRedisDashboard) SetRejectedConnections(v int32)`

SetRejectedConnections sets RejectedConnections field to given value.

### HasRejectedConnections

`func (o *EngineportsRedisDashboard) HasRejectedConnections() bool`

HasRejectedConnections returns a boolean if a field has been set.

### GetTotalConnectionsReceived

`func (o *EngineportsRedisDashboard) GetTotalConnectionsReceived() int32`

GetTotalConnectionsReceived returns the TotalConnectionsReceived field if non-nil, zero value otherwise.

### GetTotalConnectionsReceivedOk

`func (o *EngineportsRedisDashboard) GetTotalConnectionsReceivedOk() (*int32, bool)`

GetTotalConnectionsReceivedOk returns a tuple with the TotalConnectionsReceived field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalConnectionsReceived

`func (o *EngineportsRedisDashboard) SetTotalConnectionsReceived(v int32)`

SetTotalConnectionsReceived sets TotalConnectionsReceived field to given value.

### HasTotalConnectionsReceived

`func (o *EngineportsRedisDashboard) HasTotalConnectionsReceived() bool`

HasTotalConnectionsReceived returns a boolean if a field has been set.

### GetUptimeSeconds

`func (o *EngineportsRedisDashboard) GetUptimeSeconds() int32`

GetUptimeSeconds returns the UptimeSeconds field if non-nil, zero value otherwise.

### GetUptimeSecondsOk

`func (o *EngineportsRedisDashboard) GetUptimeSecondsOk() (*int32, bool)`

GetUptimeSecondsOk returns a tuple with the UptimeSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimeSeconds

`func (o *EngineportsRedisDashboard) SetUptimeSeconds(v int32)`

SetUptimeSeconds sets UptimeSeconds field to given value.

### HasUptimeSeconds

`func (o *EngineportsRedisDashboard) HasUptimeSeconds() bool`

HasUptimeSeconds returns a boolean if a field has been set.

### GetUsedMemoryBytes

`func (o *EngineportsRedisDashboard) GetUsedMemoryBytes() int32`

GetUsedMemoryBytes returns the UsedMemoryBytes field if non-nil, zero value otherwise.

### GetUsedMemoryBytesOk

`func (o *EngineportsRedisDashboard) GetUsedMemoryBytesOk() (*int32, bool)`

GetUsedMemoryBytesOk returns a tuple with the UsedMemoryBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedMemoryBytes

`func (o *EngineportsRedisDashboard) SetUsedMemoryBytes(v int32)`

SetUsedMemoryBytes sets UsedMemoryBytes field to given value.

### HasUsedMemoryBytes

`func (o *EngineportsRedisDashboard) HasUsedMemoryBytes() bool`

HasUsedMemoryBytes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


