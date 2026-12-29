# HandlersDatabaseStatusResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowedAddresses** | Pointer to **[]string** | AllowedAddresses (FR-L-3, BAR-8372, Rocky&#39;s 2 Dec ruling): the customer&#39;s CIDR list — NULL means \&quot;no list\&quot;: a public row is reachable from the whole internet (BAR-8268, unchanged) and a private row is unreachable anyway. A non-nil list narrows a public row to exactly these networks; ValidateConfiguration refuses any list on a private row (the door is exposure, never the list). Stored entries are canonical: bare IPv4 -&gt; /32, host bits refused, 0.0.0.0/0 refused, at most DatabaseAllowedAddressesMax entries. | [optional] 
**BackupBucketName** | Pointer to **string** |  | [optional] 
**BackupDestination** | Pointer to **string** | BAR-12412 PR 2: the install record&#39;s durability destination, the same field and best-effort contract as the detail route&#39;s &#x60;backup_destination&#x60; (BAR-12284) — the console&#39;s upgrade follow and its pre-press warning discriminate on it (\&quot;\&quot; &#x3D; the install names no destination). Best effort like its detail sibling: a read that does not answer serves \&quot;\&quot;, and a legacy install (no record) reads \&quot;\&quot; too — its upgrade verb refuses separately (409) before any follow starts. | [optional] 
**BackupEnabled** | Pointer to **bool** | Backups | [optional] 
**BackupRetention** | Pointer to **string** | BackupRetention is the per-database retention preset word (BAR-17452): \&quot;\&quot; (never set — the 14d default rides) or one of DatabaseBackupRetentionPresets. The engine&#39;s install record carries the landed preset (the durability policy&#39;s RetentionPreset); the row is the intent the durability compile maps from, exactly like the schedule and destination above. | [optional] 
**BackupSchedule** | Pointer to **string** |  | [optional] 
**BindingEnv** | Pointer to [**[]ModelsDatabaseBindingVar**](ModelsDatabaseBindingVar.md) | App-binding env-var contract (FR-L-4, BAR-8269): the env-var NAMES an application bound to this database reads its connection facts through. Platform defaults per engine at create; customer-editable before the app deploys. The password coordinate resolves to the row&#39;s named secret at bind time — the contract carries no value. | [optional] 
**CacheType** | Pointer to [**ModelsCacheType**](ModelsCacheType.md) | CacheType carries the cache offer&#39;s variant (BAR-2024 story pass, FR-D-13 ruling 6 + Cluster at launch): redis rows are redis_standalone (the BAR-5321 single-instance bundle) or redis_cluster (the 6-node sharded bundle the catalog publishes as \&quot;redis-cluster\&quot;). The column&#39;s STORED default is the empty string: a redis-flavored column default would stamp postgres and mariadb rows on insert too (review r1 — GORM omits a zero-valued field that carries a default tag, so the column default landed under every engine and the API answered \&quot;redis_standalone\&quot; for a postgres row). The migration backfills the pre-existing redis rows to redis_standalone, so every redis row keeps its meaning; non-redis rows store \&quot;\&quot; and OMIT the field on the wire (BAR-10549: the field is omitempty — cache_type is a redis-only value and client-go&#39;s generated CacheType enum refuses \&quot;\&quot; on decode, so an empty variant must never ride a relational row; a non-redis create carrying a cache_type is still refused, the config gate). \&quot;\&quot; on a redis row reads as standalone at every consumer: BeforeCreate normalizes it, the bundle router only switches on redis_cluster, and the day-2 stop/start arm patches the cluster&#39;s StatefulSet instead of a Deployment (dbops). | [optional] 
**ClusterId** | Pointer to **int32** |  | [optional] 
**CpuLimit** | Pointer to **string** | e.g. 1000m | [optional] 
**CpuRequest** | Pointer to **string** | Resource configuration | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**CreatedByUserId** | Pointer to **int32** |  | [optional] 
**Exposure** | Pointer to [**ModelsDatabaseExposure**](ModelsDatabaseExposure.md) | Exposure choice (FR-L-3, Rocky&#39;s BAR-8280 ruling): the CHOICE only — never a stored address. See the DatabaseExposure type comment. | [optional] 
**ExposureAssignedAt** | Pointer to **string** |  | [optional] 
**ExposurePort** | Pointer to **int32** |  | [optional] 
**ExposureProbeCheckedAt** | Pointer to **string** |  | [optional] 
**ExposureProbeReason** | Pointer to **string** |  | [optional] 
**ExposureProbeStatus** | Pointer to **string** | Exposure probe record (BAR-8920): the platform&#39;s outside-in verdict, recorded AFTER the deploy publishes the door (and on every on-demand re-check): dial the published host:port from the platform&#39;s own egress, complete the engine&#39;s TLS handshake as a client (plain TCP success is never \&quot;verified\&quot;), and store the honest outcome — Status (reachable/refused/unreachable/unknown) with the TLS outcome named separately — plus the plain-words reason and WHEN it was checked. Empty Status means no probe has run yet; the detail renders the pending line (\&quot;not verified yet — checked when the deploy finishes\&quot;), never green, never a blank. A private row carries none of these (BeforeSave clears them with the port). | [optional] 
**ExposureProbeTls** | Pointer to **string** |  | [optional] 
**ExposureRulesConfirmedAt** | Pointer to **string** | ExposureRulesConfirmedAt (BAR-8374, Rocky&#39;s 5 Dec ruling, BAR-9801): the rules-confirmed fact a listed door&#39;s probe line needs. The proof of a listed door is two facts together: every machine confirmed the rules for this door&#39;s port, AND the platform&#39;s outside-in check did not get through. This field carries the first fact — set when the converge that precedes the probe returned success on EVERY live machine (the deploy&#39;s publish leg and the PATCH tx, on converge success), cleared when a converge fails, when the list changes without a converge, and on the private lifecycle reset. NULL &#x3D; the rules are not confirmed (or unknown): a listed door then never renders the passing line, whatever the check saw. | [optional] 
**HaEnabled** | Pointer to **bool** | High availability | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**LastUsedAt** | Pointer to **string** |  | [optional] 
**MaxReplicaLagSeconds** | Pointer to **float32** |  | [optional] 
**MemoryLimit** | Pointer to **string** | e.g. 1Gi | [optional] 
**MemoryRequest** | Pointer to **string** | e.g. 128Mi | [optional] 
**Name** | Pointer to **string** | Basic configuration | [optional] 
**Namespace** | Pointer to **string** |  | [optional] 
**OrgId** | Pointer to **int32** |  | [optional] 
**ProjectId** | Pointer to **int32** |  | [optional] 
**ProvisionedAt** | Pointer to **string** |  | [optional] 
**ReplicaCount** | Pointer to **int32** |  | [optional] 
**S3ConnectionId** | Pointer to **int32** |  | [optional] 
**Status** | Pointer to [**ModelsDatabaseStatus**](ModelsDatabaseStatus.md) | Status | [optional] 
**StatusMessage** | Pointer to **string** |  | [optional] 
**StorageClass** | Pointer to **string** |  | [optional] 
**StorageSize** | Pointer to **string** | Storage configuration | [optional] 
**Type** | Pointer to [**ModelsDatabaseType**](ModelsDatabaseType.md) |  | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 
**Version** | Pointer to **string** |  | [optional] 
**Volume** | Pointer to **map[string]interface{}** |  | [optional] 

## Methods

### NewHandlersDatabaseStatusResponse

`func NewHandlersDatabaseStatusResponse() *HandlersDatabaseStatusResponse`

NewHandlersDatabaseStatusResponse instantiates a new HandlersDatabaseStatusResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseStatusResponseWithDefaults

`func NewHandlersDatabaseStatusResponseWithDefaults() *HandlersDatabaseStatusResponse`

NewHandlersDatabaseStatusResponseWithDefaults instantiates a new HandlersDatabaseStatusResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowedAddresses

`func (o *HandlersDatabaseStatusResponse) GetAllowedAddresses() []string`

GetAllowedAddresses returns the AllowedAddresses field if non-nil, zero value otherwise.

### GetAllowedAddressesOk

`func (o *HandlersDatabaseStatusResponse) GetAllowedAddressesOk() (*[]string, bool)`

GetAllowedAddressesOk returns a tuple with the AllowedAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedAddresses

`func (o *HandlersDatabaseStatusResponse) SetAllowedAddresses(v []string)`

SetAllowedAddresses sets AllowedAddresses field to given value.

### HasAllowedAddresses

`func (o *HandlersDatabaseStatusResponse) HasAllowedAddresses() bool`

HasAllowedAddresses returns a boolean if a field has been set.

### GetBackupBucketName

`func (o *HandlersDatabaseStatusResponse) GetBackupBucketName() string`

GetBackupBucketName returns the BackupBucketName field if non-nil, zero value otherwise.

### GetBackupBucketNameOk

`func (o *HandlersDatabaseStatusResponse) GetBackupBucketNameOk() (*string, bool)`

GetBackupBucketNameOk returns a tuple with the BackupBucketName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupBucketName

`func (o *HandlersDatabaseStatusResponse) SetBackupBucketName(v string)`

SetBackupBucketName sets BackupBucketName field to given value.

### HasBackupBucketName

`func (o *HandlersDatabaseStatusResponse) HasBackupBucketName() bool`

HasBackupBucketName returns a boolean if a field has been set.

### GetBackupDestination

`func (o *HandlersDatabaseStatusResponse) GetBackupDestination() string`

GetBackupDestination returns the BackupDestination field if non-nil, zero value otherwise.

### GetBackupDestinationOk

`func (o *HandlersDatabaseStatusResponse) GetBackupDestinationOk() (*string, bool)`

GetBackupDestinationOk returns a tuple with the BackupDestination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupDestination

`func (o *HandlersDatabaseStatusResponse) SetBackupDestination(v string)`

SetBackupDestination sets BackupDestination field to given value.

### HasBackupDestination

`func (o *HandlersDatabaseStatusResponse) HasBackupDestination() bool`

HasBackupDestination returns a boolean if a field has been set.

### GetBackupEnabled

`func (o *HandlersDatabaseStatusResponse) GetBackupEnabled() bool`

GetBackupEnabled returns the BackupEnabled field if non-nil, zero value otherwise.

### GetBackupEnabledOk

`func (o *HandlersDatabaseStatusResponse) GetBackupEnabledOk() (*bool, bool)`

GetBackupEnabledOk returns a tuple with the BackupEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupEnabled

`func (o *HandlersDatabaseStatusResponse) SetBackupEnabled(v bool)`

SetBackupEnabled sets BackupEnabled field to given value.

### HasBackupEnabled

`func (o *HandlersDatabaseStatusResponse) HasBackupEnabled() bool`

HasBackupEnabled returns a boolean if a field has been set.

### GetBackupRetention

`func (o *HandlersDatabaseStatusResponse) GetBackupRetention() string`

GetBackupRetention returns the BackupRetention field if non-nil, zero value otherwise.

### GetBackupRetentionOk

`func (o *HandlersDatabaseStatusResponse) GetBackupRetentionOk() (*string, bool)`

GetBackupRetentionOk returns a tuple with the BackupRetention field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupRetention

`func (o *HandlersDatabaseStatusResponse) SetBackupRetention(v string)`

SetBackupRetention sets BackupRetention field to given value.

### HasBackupRetention

`func (o *HandlersDatabaseStatusResponse) HasBackupRetention() bool`

HasBackupRetention returns a boolean if a field has been set.

### GetBackupSchedule

`func (o *HandlersDatabaseStatusResponse) GetBackupSchedule() string`

GetBackupSchedule returns the BackupSchedule field if non-nil, zero value otherwise.

### GetBackupScheduleOk

`func (o *HandlersDatabaseStatusResponse) GetBackupScheduleOk() (*string, bool)`

GetBackupScheduleOk returns a tuple with the BackupSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupSchedule

`func (o *HandlersDatabaseStatusResponse) SetBackupSchedule(v string)`

SetBackupSchedule sets BackupSchedule field to given value.

### HasBackupSchedule

`func (o *HandlersDatabaseStatusResponse) HasBackupSchedule() bool`

HasBackupSchedule returns a boolean if a field has been set.

### GetBindingEnv

`func (o *HandlersDatabaseStatusResponse) GetBindingEnv() []ModelsDatabaseBindingVar`

GetBindingEnv returns the BindingEnv field if non-nil, zero value otherwise.

### GetBindingEnvOk

`func (o *HandlersDatabaseStatusResponse) GetBindingEnvOk() (*[]ModelsDatabaseBindingVar, bool)`

GetBindingEnvOk returns a tuple with the BindingEnv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBindingEnv

`func (o *HandlersDatabaseStatusResponse) SetBindingEnv(v []ModelsDatabaseBindingVar)`

SetBindingEnv sets BindingEnv field to given value.

### HasBindingEnv

`func (o *HandlersDatabaseStatusResponse) HasBindingEnv() bool`

HasBindingEnv returns a boolean if a field has been set.

### GetCacheType

`func (o *HandlersDatabaseStatusResponse) GetCacheType() ModelsCacheType`

GetCacheType returns the CacheType field if non-nil, zero value otherwise.

### GetCacheTypeOk

`func (o *HandlersDatabaseStatusResponse) GetCacheTypeOk() (*ModelsCacheType, bool)`

GetCacheTypeOk returns a tuple with the CacheType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheType

`func (o *HandlersDatabaseStatusResponse) SetCacheType(v ModelsCacheType)`

SetCacheType sets CacheType field to given value.

### HasCacheType

`func (o *HandlersDatabaseStatusResponse) HasCacheType() bool`

HasCacheType returns a boolean if a field has been set.

### GetClusterId

`func (o *HandlersDatabaseStatusResponse) GetClusterId() int32`

GetClusterId returns the ClusterId field if non-nil, zero value otherwise.

### GetClusterIdOk

`func (o *HandlersDatabaseStatusResponse) GetClusterIdOk() (*int32, bool)`

GetClusterIdOk returns a tuple with the ClusterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterId

`func (o *HandlersDatabaseStatusResponse) SetClusterId(v int32)`

SetClusterId sets ClusterId field to given value.

### HasClusterId

`func (o *HandlersDatabaseStatusResponse) HasClusterId() bool`

HasClusterId returns a boolean if a field has been set.

### GetCpuLimit

`func (o *HandlersDatabaseStatusResponse) GetCpuLimit() string`

GetCpuLimit returns the CpuLimit field if non-nil, zero value otherwise.

### GetCpuLimitOk

`func (o *HandlersDatabaseStatusResponse) GetCpuLimitOk() (*string, bool)`

GetCpuLimitOk returns a tuple with the CpuLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpuLimit

`func (o *HandlersDatabaseStatusResponse) SetCpuLimit(v string)`

SetCpuLimit sets CpuLimit field to given value.

### HasCpuLimit

`func (o *HandlersDatabaseStatusResponse) HasCpuLimit() bool`

HasCpuLimit returns a boolean if a field has been set.

### GetCpuRequest

`func (o *HandlersDatabaseStatusResponse) GetCpuRequest() string`

GetCpuRequest returns the CpuRequest field if non-nil, zero value otherwise.

### GetCpuRequestOk

`func (o *HandlersDatabaseStatusResponse) GetCpuRequestOk() (*string, bool)`

GetCpuRequestOk returns a tuple with the CpuRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpuRequest

`func (o *HandlersDatabaseStatusResponse) SetCpuRequest(v string)`

SetCpuRequest sets CpuRequest field to given value.

### HasCpuRequest

`func (o *HandlersDatabaseStatusResponse) HasCpuRequest() bool`

HasCpuRequest returns a boolean if a field has been set.

### GetCreatedAt

`func (o *HandlersDatabaseStatusResponse) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HandlersDatabaseStatusResponse) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HandlersDatabaseStatusResponse) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HandlersDatabaseStatusResponse) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedByUserId

`func (o *HandlersDatabaseStatusResponse) GetCreatedByUserId() int32`

GetCreatedByUserId returns the CreatedByUserId field if non-nil, zero value otherwise.

### GetCreatedByUserIdOk

`func (o *HandlersDatabaseStatusResponse) GetCreatedByUserIdOk() (*int32, bool)`

GetCreatedByUserIdOk returns a tuple with the CreatedByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByUserId

`func (o *HandlersDatabaseStatusResponse) SetCreatedByUserId(v int32)`

SetCreatedByUserId sets CreatedByUserId field to given value.

### HasCreatedByUserId

`func (o *HandlersDatabaseStatusResponse) HasCreatedByUserId() bool`

HasCreatedByUserId returns a boolean if a field has been set.

### GetExposure

`func (o *HandlersDatabaseStatusResponse) GetExposure() ModelsDatabaseExposure`

GetExposure returns the Exposure field if non-nil, zero value otherwise.

### GetExposureOk

`func (o *HandlersDatabaseStatusResponse) GetExposureOk() (*ModelsDatabaseExposure, bool)`

GetExposureOk returns a tuple with the Exposure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposure

`func (o *HandlersDatabaseStatusResponse) SetExposure(v ModelsDatabaseExposure)`

SetExposure sets Exposure field to given value.

### HasExposure

`func (o *HandlersDatabaseStatusResponse) HasExposure() bool`

HasExposure returns a boolean if a field has been set.

### GetExposureAssignedAt

`func (o *HandlersDatabaseStatusResponse) GetExposureAssignedAt() string`

GetExposureAssignedAt returns the ExposureAssignedAt field if non-nil, zero value otherwise.

### GetExposureAssignedAtOk

`func (o *HandlersDatabaseStatusResponse) GetExposureAssignedAtOk() (*string, bool)`

GetExposureAssignedAtOk returns a tuple with the ExposureAssignedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposureAssignedAt

`func (o *HandlersDatabaseStatusResponse) SetExposureAssignedAt(v string)`

SetExposureAssignedAt sets ExposureAssignedAt field to given value.

### HasExposureAssignedAt

`func (o *HandlersDatabaseStatusResponse) HasExposureAssignedAt() bool`

HasExposureAssignedAt returns a boolean if a field has been set.

### GetExposurePort

`func (o *HandlersDatabaseStatusResponse) GetExposurePort() int32`

GetExposurePort returns the ExposurePort field if non-nil, zero value otherwise.

### GetExposurePortOk

`func (o *HandlersDatabaseStatusResponse) GetExposurePortOk() (*int32, bool)`

GetExposurePortOk returns a tuple with the ExposurePort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposurePort

`func (o *HandlersDatabaseStatusResponse) SetExposurePort(v int32)`

SetExposurePort sets ExposurePort field to given value.

### HasExposurePort

`func (o *HandlersDatabaseStatusResponse) HasExposurePort() bool`

HasExposurePort returns a boolean if a field has been set.

### GetExposureProbeCheckedAt

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeCheckedAt() string`

GetExposureProbeCheckedAt returns the ExposureProbeCheckedAt field if non-nil, zero value otherwise.

### GetExposureProbeCheckedAtOk

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeCheckedAtOk() (*string, bool)`

GetExposureProbeCheckedAtOk returns a tuple with the ExposureProbeCheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposureProbeCheckedAt

`func (o *HandlersDatabaseStatusResponse) SetExposureProbeCheckedAt(v string)`

SetExposureProbeCheckedAt sets ExposureProbeCheckedAt field to given value.

### HasExposureProbeCheckedAt

`func (o *HandlersDatabaseStatusResponse) HasExposureProbeCheckedAt() bool`

HasExposureProbeCheckedAt returns a boolean if a field has been set.

### GetExposureProbeReason

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeReason() string`

GetExposureProbeReason returns the ExposureProbeReason field if non-nil, zero value otherwise.

### GetExposureProbeReasonOk

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeReasonOk() (*string, bool)`

GetExposureProbeReasonOk returns a tuple with the ExposureProbeReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposureProbeReason

`func (o *HandlersDatabaseStatusResponse) SetExposureProbeReason(v string)`

SetExposureProbeReason sets ExposureProbeReason field to given value.

### HasExposureProbeReason

`func (o *HandlersDatabaseStatusResponse) HasExposureProbeReason() bool`

HasExposureProbeReason returns a boolean if a field has been set.

### GetExposureProbeStatus

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeStatus() string`

GetExposureProbeStatus returns the ExposureProbeStatus field if non-nil, zero value otherwise.

### GetExposureProbeStatusOk

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeStatusOk() (*string, bool)`

GetExposureProbeStatusOk returns a tuple with the ExposureProbeStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposureProbeStatus

`func (o *HandlersDatabaseStatusResponse) SetExposureProbeStatus(v string)`

SetExposureProbeStatus sets ExposureProbeStatus field to given value.

### HasExposureProbeStatus

`func (o *HandlersDatabaseStatusResponse) HasExposureProbeStatus() bool`

HasExposureProbeStatus returns a boolean if a field has been set.

### GetExposureProbeTls

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeTls() string`

GetExposureProbeTls returns the ExposureProbeTls field if non-nil, zero value otherwise.

### GetExposureProbeTlsOk

`func (o *HandlersDatabaseStatusResponse) GetExposureProbeTlsOk() (*string, bool)`

GetExposureProbeTlsOk returns a tuple with the ExposureProbeTls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposureProbeTls

`func (o *HandlersDatabaseStatusResponse) SetExposureProbeTls(v string)`

SetExposureProbeTls sets ExposureProbeTls field to given value.

### HasExposureProbeTls

`func (o *HandlersDatabaseStatusResponse) HasExposureProbeTls() bool`

HasExposureProbeTls returns a boolean if a field has been set.

### GetExposureRulesConfirmedAt

`func (o *HandlersDatabaseStatusResponse) GetExposureRulesConfirmedAt() string`

GetExposureRulesConfirmedAt returns the ExposureRulesConfirmedAt field if non-nil, zero value otherwise.

### GetExposureRulesConfirmedAtOk

`func (o *HandlersDatabaseStatusResponse) GetExposureRulesConfirmedAtOk() (*string, bool)`

GetExposureRulesConfirmedAtOk returns a tuple with the ExposureRulesConfirmedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposureRulesConfirmedAt

`func (o *HandlersDatabaseStatusResponse) SetExposureRulesConfirmedAt(v string)`

SetExposureRulesConfirmedAt sets ExposureRulesConfirmedAt field to given value.

### HasExposureRulesConfirmedAt

`func (o *HandlersDatabaseStatusResponse) HasExposureRulesConfirmedAt() bool`

HasExposureRulesConfirmedAt returns a boolean if a field has been set.

### GetHaEnabled

`func (o *HandlersDatabaseStatusResponse) GetHaEnabled() bool`

GetHaEnabled returns the HaEnabled field if non-nil, zero value otherwise.

### GetHaEnabledOk

`func (o *HandlersDatabaseStatusResponse) GetHaEnabledOk() (*bool, bool)`

GetHaEnabledOk returns a tuple with the HaEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHaEnabled

`func (o *HandlersDatabaseStatusResponse) SetHaEnabled(v bool)`

SetHaEnabled sets HaEnabled field to given value.

### HasHaEnabled

`func (o *HandlersDatabaseStatusResponse) HasHaEnabled() bool`

HasHaEnabled returns a boolean if a field has been set.

### GetId

`func (o *HandlersDatabaseStatusResponse) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *HandlersDatabaseStatusResponse) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *HandlersDatabaseStatusResponse) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *HandlersDatabaseStatusResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastUsedAt

`func (o *HandlersDatabaseStatusResponse) GetLastUsedAt() string`

GetLastUsedAt returns the LastUsedAt field if non-nil, zero value otherwise.

### GetLastUsedAtOk

`func (o *HandlersDatabaseStatusResponse) GetLastUsedAtOk() (*string, bool)`

GetLastUsedAtOk returns a tuple with the LastUsedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUsedAt

`func (o *HandlersDatabaseStatusResponse) SetLastUsedAt(v string)`

SetLastUsedAt sets LastUsedAt field to given value.

### HasLastUsedAt

`func (o *HandlersDatabaseStatusResponse) HasLastUsedAt() bool`

HasLastUsedAt returns a boolean if a field has been set.

### GetMaxReplicaLagSeconds

`func (o *HandlersDatabaseStatusResponse) GetMaxReplicaLagSeconds() float32`

GetMaxReplicaLagSeconds returns the MaxReplicaLagSeconds field if non-nil, zero value otherwise.

### GetMaxReplicaLagSecondsOk

`func (o *HandlersDatabaseStatusResponse) GetMaxReplicaLagSecondsOk() (*float32, bool)`

GetMaxReplicaLagSecondsOk returns a tuple with the MaxReplicaLagSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxReplicaLagSeconds

`func (o *HandlersDatabaseStatusResponse) SetMaxReplicaLagSeconds(v float32)`

SetMaxReplicaLagSeconds sets MaxReplicaLagSeconds field to given value.

### HasMaxReplicaLagSeconds

`func (o *HandlersDatabaseStatusResponse) HasMaxReplicaLagSeconds() bool`

HasMaxReplicaLagSeconds returns a boolean if a field has been set.

### GetMemoryLimit

`func (o *HandlersDatabaseStatusResponse) GetMemoryLimit() string`

GetMemoryLimit returns the MemoryLimit field if non-nil, zero value otherwise.

### GetMemoryLimitOk

`func (o *HandlersDatabaseStatusResponse) GetMemoryLimitOk() (*string, bool)`

GetMemoryLimitOk returns a tuple with the MemoryLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemoryLimit

`func (o *HandlersDatabaseStatusResponse) SetMemoryLimit(v string)`

SetMemoryLimit sets MemoryLimit field to given value.

### HasMemoryLimit

`func (o *HandlersDatabaseStatusResponse) HasMemoryLimit() bool`

HasMemoryLimit returns a boolean if a field has been set.

### GetMemoryRequest

`func (o *HandlersDatabaseStatusResponse) GetMemoryRequest() string`

GetMemoryRequest returns the MemoryRequest field if non-nil, zero value otherwise.

### GetMemoryRequestOk

`func (o *HandlersDatabaseStatusResponse) GetMemoryRequestOk() (*string, bool)`

GetMemoryRequestOk returns a tuple with the MemoryRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemoryRequest

`func (o *HandlersDatabaseStatusResponse) SetMemoryRequest(v string)`

SetMemoryRequest sets MemoryRequest field to given value.

### HasMemoryRequest

`func (o *HandlersDatabaseStatusResponse) HasMemoryRequest() bool`

HasMemoryRequest returns a boolean if a field has been set.

### GetName

`func (o *HandlersDatabaseStatusResponse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HandlersDatabaseStatusResponse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HandlersDatabaseStatusResponse) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HandlersDatabaseStatusResponse) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNamespace

`func (o *HandlersDatabaseStatusResponse) GetNamespace() string`

GetNamespace returns the Namespace field if non-nil, zero value otherwise.

### GetNamespaceOk

`func (o *HandlersDatabaseStatusResponse) GetNamespaceOk() (*string, bool)`

GetNamespaceOk returns a tuple with the Namespace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespace

`func (o *HandlersDatabaseStatusResponse) SetNamespace(v string)`

SetNamespace sets Namespace field to given value.

### HasNamespace

`func (o *HandlersDatabaseStatusResponse) HasNamespace() bool`

HasNamespace returns a boolean if a field has been set.

### GetOrgId

`func (o *HandlersDatabaseStatusResponse) GetOrgId() int32`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *HandlersDatabaseStatusResponse) GetOrgIdOk() (*int32, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *HandlersDatabaseStatusResponse) SetOrgId(v int32)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *HandlersDatabaseStatusResponse) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetProjectId

`func (o *HandlersDatabaseStatusResponse) GetProjectId() int32`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *HandlersDatabaseStatusResponse) GetProjectIdOk() (*int32, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *HandlersDatabaseStatusResponse) SetProjectId(v int32)`

SetProjectId sets ProjectId field to given value.

### HasProjectId

`func (o *HandlersDatabaseStatusResponse) HasProjectId() bool`

HasProjectId returns a boolean if a field has been set.

### GetProvisionedAt

`func (o *HandlersDatabaseStatusResponse) GetProvisionedAt() string`

GetProvisionedAt returns the ProvisionedAt field if non-nil, zero value otherwise.

### GetProvisionedAtOk

`func (o *HandlersDatabaseStatusResponse) GetProvisionedAtOk() (*string, bool)`

GetProvisionedAtOk returns a tuple with the ProvisionedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvisionedAt

`func (o *HandlersDatabaseStatusResponse) SetProvisionedAt(v string)`

SetProvisionedAt sets ProvisionedAt field to given value.

### HasProvisionedAt

`func (o *HandlersDatabaseStatusResponse) HasProvisionedAt() bool`

HasProvisionedAt returns a boolean if a field has been set.

### GetReplicaCount

`func (o *HandlersDatabaseStatusResponse) GetReplicaCount() int32`

GetReplicaCount returns the ReplicaCount field if non-nil, zero value otherwise.

### GetReplicaCountOk

`func (o *HandlersDatabaseStatusResponse) GetReplicaCountOk() (*int32, bool)`

GetReplicaCountOk returns a tuple with the ReplicaCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplicaCount

`func (o *HandlersDatabaseStatusResponse) SetReplicaCount(v int32)`

SetReplicaCount sets ReplicaCount field to given value.

### HasReplicaCount

`func (o *HandlersDatabaseStatusResponse) HasReplicaCount() bool`

HasReplicaCount returns a boolean if a field has been set.

### GetS3ConnectionId

`func (o *HandlersDatabaseStatusResponse) GetS3ConnectionId() int32`

GetS3ConnectionId returns the S3ConnectionId field if non-nil, zero value otherwise.

### GetS3ConnectionIdOk

`func (o *HandlersDatabaseStatusResponse) GetS3ConnectionIdOk() (*int32, bool)`

GetS3ConnectionIdOk returns a tuple with the S3ConnectionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetS3ConnectionId

`func (o *HandlersDatabaseStatusResponse) SetS3ConnectionId(v int32)`

SetS3ConnectionId sets S3ConnectionId field to given value.

### HasS3ConnectionId

`func (o *HandlersDatabaseStatusResponse) HasS3ConnectionId() bool`

HasS3ConnectionId returns a boolean if a field has been set.

### GetStatus

`func (o *HandlersDatabaseStatusResponse) GetStatus() ModelsDatabaseStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HandlersDatabaseStatusResponse) GetStatusOk() (*ModelsDatabaseStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HandlersDatabaseStatusResponse) SetStatus(v ModelsDatabaseStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *HandlersDatabaseStatusResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusMessage

`func (o *HandlersDatabaseStatusResponse) GetStatusMessage() string`

GetStatusMessage returns the StatusMessage field if non-nil, zero value otherwise.

### GetStatusMessageOk

`func (o *HandlersDatabaseStatusResponse) GetStatusMessageOk() (*string, bool)`

GetStatusMessageOk returns a tuple with the StatusMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusMessage

`func (o *HandlersDatabaseStatusResponse) SetStatusMessage(v string)`

SetStatusMessage sets StatusMessage field to given value.

### HasStatusMessage

`func (o *HandlersDatabaseStatusResponse) HasStatusMessage() bool`

HasStatusMessage returns a boolean if a field has been set.

### GetStorageClass

`func (o *HandlersDatabaseStatusResponse) GetStorageClass() string`

GetStorageClass returns the StorageClass field if non-nil, zero value otherwise.

### GetStorageClassOk

`func (o *HandlersDatabaseStatusResponse) GetStorageClassOk() (*string, bool)`

GetStorageClassOk returns a tuple with the StorageClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageClass

`func (o *HandlersDatabaseStatusResponse) SetStorageClass(v string)`

SetStorageClass sets StorageClass field to given value.

### HasStorageClass

`func (o *HandlersDatabaseStatusResponse) HasStorageClass() bool`

HasStorageClass returns a boolean if a field has been set.

### GetStorageSize

`func (o *HandlersDatabaseStatusResponse) GetStorageSize() string`

GetStorageSize returns the StorageSize field if non-nil, zero value otherwise.

### GetStorageSizeOk

`func (o *HandlersDatabaseStatusResponse) GetStorageSizeOk() (*string, bool)`

GetStorageSizeOk returns a tuple with the StorageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageSize

`func (o *HandlersDatabaseStatusResponse) SetStorageSize(v string)`

SetStorageSize sets StorageSize field to given value.

### HasStorageSize

`func (o *HandlersDatabaseStatusResponse) HasStorageSize() bool`

HasStorageSize returns a boolean if a field has been set.

### GetType

`func (o *HandlersDatabaseStatusResponse) GetType() ModelsDatabaseType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HandlersDatabaseStatusResponse) GetTypeOk() (*ModelsDatabaseType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HandlersDatabaseStatusResponse) SetType(v ModelsDatabaseType)`

SetType sets Type field to given value.

### HasType

`func (o *HandlersDatabaseStatusResponse) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *HandlersDatabaseStatusResponse) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *HandlersDatabaseStatusResponse) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *HandlersDatabaseStatusResponse) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *HandlersDatabaseStatusResponse) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetVersion

`func (o *HandlersDatabaseStatusResponse) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *HandlersDatabaseStatusResponse) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *HandlersDatabaseStatusResponse) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *HandlersDatabaseStatusResponse) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetVolume

`func (o *HandlersDatabaseStatusResponse) GetVolume() map[string]interface{}`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *HandlersDatabaseStatusResponse) GetVolumeOk() (*map[string]interface{}, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *HandlersDatabaseStatusResponse) SetVolume(v map[string]interface{})`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *HandlersDatabaseStatusResponse) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


