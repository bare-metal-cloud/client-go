# ServicesDatabaseConnectionInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowedAddresses** | Pointer to **[]string** | Allow-list block (BAR-8372, Rocky&#39;s 2 Dec ruling): the row&#39;s stored list, RAW — display never rewrites it (the console may fold a long list behind \&quot;show all\&quot;, it never drops or edits entries) — next to its customer phrase (\&quot;From 203.0.113.5, 198.51.100.0/24\&quot;). Absent on \&quot;no list\&quot;: a public row without one is reachable from the whole internet (BAR-8268, unchanged). | [optional] 
**AllowedAddressesPhrase** | Pointer to **string** |  | [optional] 
**BindingEnv** | Pointer to [**[]ModelsDatabaseBindingVar**](ModelsDatabaseBindingVar.md) | BindingEnv is the row&#39;s app-binding env-var contract (BAR-8269, FR-L-4): the NAMES an application bound to this database reads the facts above through. Names only — the password coordinate resolves to the row&#39;s named secret at bind time; no credential value rides this field. | [optional] 
**ConnectionStrings** | Pointer to **map[string]string** | Connection strings | [optional] 
**DatabaseName** | Pointer to **string** | Basic connection info | [optional] 
**Exposure** | Pointer to **string** | Exposure block (BAR-8268, Rocky&#39;s BAR-8280 ruling change 5 — honest detail): the row&#39;s exposure choice and, for a public row, the derived public door. The HOST is derived at READ time from the cluster&#39;s edge-hostname row (never stored on the database row — the address-change handler&#39;s IP updates stay correct without touching rows); PublicPort is 0 only while the deploy has not stamped it yet and ExposureNote says so — a port is NEVER rendered as 0 to a customer, and a host is never fabricated. | [optional] 
**ExposureNote** | Pointer to **string** |  | [optional] 
**HaEnabled** | Pointer to **bool** | HA info (if enabled) | [optional] 
**Host** | Pointer to **string** | Internal K8s service DNS | [optional] 
**Namespace** | Pointer to **string** | Metadata | [optional] 
**Password** | Pointer to **string** | Password is ALWAYS \&quot;\&quot; (BAR-11613): no value and no mask placeholder ever rides this field — the mask read as a credential was the BAR-11333 walk&#39;s 1045-forever failure. Where the real password lives is password_source below. | [optional] 
**PasswordSource** | Pointer to [**ServicesDatabasePasswordSource**](ServicesDatabasePasswordSource.md) | PasswordSource (BAR-11613) points at the Secret+key a client reads the real password from. Omitted when the row carries only the vault escrow pointer. | [optional] 
**Port** | Pointer to **int32** | 5432, 27017, 3306 | [optional] 
**PrimaryHost** | Pointer to **string** |  | [optional] 
**ProbeCheckedAt** | Pointer to **string** |  | [optional] 
**ProbeLine** | Pointer to **string** |  | [optional] 
**ProbeReason** | Pointer to **string** |  | [optional] 
**ProbeStatus** | Pointer to **string** | Probe record (BAR-8920): the platform&#39;s outside-in verdict on the public door — status (reachable/refused/unreachable/unknown), the TLS outcome named separately (plain TCP success is never \&quot;verified\&quot;), the plain-words reason, and when it was checked. ProbeLine is the honest customer line: \&quot;Reachable from the internet — checked &lt;time&gt;\&quot; ONLY for reachable + TLS-ok; \&quot;Not verified yet — checked when the deploy finishes\&quot; while no probe has run. Never green before the probe ran, never 0, never blank. | [optional] 
**ProbeTls** | Pointer to **string** |  | [optional] 
**PublicHost** | Pointer to **string** |  | [optional] 
**PublicPort** | Pointer to **int32** |  | [optional] 
**ReplicaHosts** | Pointer to **[]string** |  | [optional] 
**SecretName** | Pointer to **string** |  | [optional] 
**ServiceEndpoint** | Pointer to **string** |  | [optional] 
**Username** | Pointer to **string** |  | [optional] 

## Methods

### NewServicesDatabaseConnectionInfo

`func NewServicesDatabaseConnectionInfo() *ServicesDatabaseConnectionInfo`

NewServicesDatabaseConnectionInfo instantiates a new ServicesDatabaseConnectionInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServicesDatabaseConnectionInfoWithDefaults

`func NewServicesDatabaseConnectionInfoWithDefaults() *ServicesDatabaseConnectionInfo`

NewServicesDatabaseConnectionInfoWithDefaults instantiates a new ServicesDatabaseConnectionInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowedAddresses

`func (o *ServicesDatabaseConnectionInfo) GetAllowedAddresses() []string`

GetAllowedAddresses returns the AllowedAddresses field if non-nil, zero value otherwise.

### GetAllowedAddressesOk

`func (o *ServicesDatabaseConnectionInfo) GetAllowedAddressesOk() (*[]string, bool)`

GetAllowedAddressesOk returns a tuple with the AllowedAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedAddresses

`func (o *ServicesDatabaseConnectionInfo) SetAllowedAddresses(v []string)`

SetAllowedAddresses sets AllowedAddresses field to given value.

### HasAllowedAddresses

`func (o *ServicesDatabaseConnectionInfo) HasAllowedAddresses() bool`

HasAllowedAddresses returns a boolean if a field has been set.

### GetAllowedAddressesPhrase

`func (o *ServicesDatabaseConnectionInfo) GetAllowedAddressesPhrase() string`

GetAllowedAddressesPhrase returns the AllowedAddressesPhrase field if non-nil, zero value otherwise.

### GetAllowedAddressesPhraseOk

`func (o *ServicesDatabaseConnectionInfo) GetAllowedAddressesPhraseOk() (*string, bool)`

GetAllowedAddressesPhraseOk returns a tuple with the AllowedAddressesPhrase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedAddressesPhrase

`func (o *ServicesDatabaseConnectionInfo) SetAllowedAddressesPhrase(v string)`

SetAllowedAddressesPhrase sets AllowedAddressesPhrase field to given value.

### HasAllowedAddressesPhrase

`func (o *ServicesDatabaseConnectionInfo) HasAllowedAddressesPhrase() bool`

HasAllowedAddressesPhrase returns a boolean if a field has been set.

### GetBindingEnv

`func (o *ServicesDatabaseConnectionInfo) GetBindingEnv() []ModelsDatabaseBindingVar`

GetBindingEnv returns the BindingEnv field if non-nil, zero value otherwise.

### GetBindingEnvOk

`func (o *ServicesDatabaseConnectionInfo) GetBindingEnvOk() (*[]ModelsDatabaseBindingVar, bool)`

GetBindingEnvOk returns a tuple with the BindingEnv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBindingEnv

`func (o *ServicesDatabaseConnectionInfo) SetBindingEnv(v []ModelsDatabaseBindingVar)`

SetBindingEnv sets BindingEnv field to given value.

### HasBindingEnv

`func (o *ServicesDatabaseConnectionInfo) HasBindingEnv() bool`

HasBindingEnv returns a boolean if a field has been set.

### GetConnectionStrings

`func (o *ServicesDatabaseConnectionInfo) GetConnectionStrings() map[string]string`

GetConnectionStrings returns the ConnectionStrings field if non-nil, zero value otherwise.

### GetConnectionStringsOk

`func (o *ServicesDatabaseConnectionInfo) GetConnectionStringsOk() (*map[string]string, bool)`

GetConnectionStringsOk returns a tuple with the ConnectionStrings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionStrings

`func (o *ServicesDatabaseConnectionInfo) SetConnectionStrings(v map[string]string)`

SetConnectionStrings sets ConnectionStrings field to given value.

### HasConnectionStrings

`func (o *ServicesDatabaseConnectionInfo) HasConnectionStrings() bool`

HasConnectionStrings returns a boolean if a field has been set.

### GetDatabaseName

`func (o *ServicesDatabaseConnectionInfo) GetDatabaseName() string`

GetDatabaseName returns the DatabaseName field if non-nil, zero value otherwise.

### GetDatabaseNameOk

`func (o *ServicesDatabaseConnectionInfo) GetDatabaseNameOk() (*string, bool)`

GetDatabaseNameOk returns a tuple with the DatabaseName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseName

`func (o *ServicesDatabaseConnectionInfo) SetDatabaseName(v string)`

SetDatabaseName sets DatabaseName field to given value.

### HasDatabaseName

`func (o *ServicesDatabaseConnectionInfo) HasDatabaseName() bool`

HasDatabaseName returns a boolean if a field has been set.

### GetExposure

`func (o *ServicesDatabaseConnectionInfo) GetExposure() string`

GetExposure returns the Exposure field if non-nil, zero value otherwise.

### GetExposureOk

`func (o *ServicesDatabaseConnectionInfo) GetExposureOk() (*string, bool)`

GetExposureOk returns a tuple with the Exposure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposure

`func (o *ServicesDatabaseConnectionInfo) SetExposure(v string)`

SetExposure sets Exposure field to given value.

### HasExposure

`func (o *ServicesDatabaseConnectionInfo) HasExposure() bool`

HasExposure returns a boolean if a field has been set.

### GetExposureNote

`func (o *ServicesDatabaseConnectionInfo) GetExposureNote() string`

GetExposureNote returns the ExposureNote field if non-nil, zero value otherwise.

### GetExposureNoteOk

`func (o *ServicesDatabaseConnectionInfo) GetExposureNoteOk() (*string, bool)`

GetExposureNoteOk returns a tuple with the ExposureNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExposureNote

`func (o *ServicesDatabaseConnectionInfo) SetExposureNote(v string)`

SetExposureNote sets ExposureNote field to given value.

### HasExposureNote

`func (o *ServicesDatabaseConnectionInfo) HasExposureNote() bool`

HasExposureNote returns a boolean if a field has been set.

### GetHaEnabled

`func (o *ServicesDatabaseConnectionInfo) GetHaEnabled() bool`

GetHaEnabled returns the HaEnabled field if non-nil, zero value otherwise.

### GetHaEnabledOk

`func (o *ServicesDatabaseConnectionInfo) GetHaEnabledOk() (*bool, bool)`

GetHaEnabledOk returns a tuple with the HaEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHaEnabled

`func (o *ServicesDatabaseConnectionInfo) SetHaEnabled(v bool)`

SetHaEnabled sets HaEnabled field to given value.

### HasHaEnabled

`func (o *ServicesDatabaseConnectionInfo) HasHaEnabled() bool`

HasHaEnabled returns a boolean if a field has been set.

### GetHost

`func (o *ServicesDatabaseConnectionInfo) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *ServicesDatabaseConnectionInfo) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *ServicesDatabaseConnectionInfo) SetHost(v string)`

SetHost sets Host field to given value.

### HasHost

`func (o *ServicesDatabaseConnectionInfo) HasHost() bool`

HasHost returns a boolean if a field has been set.

### GetNamespace

`func (o *ServicesDatabaseConnectionInfo) GetNamespace() string`

GetNamespace returns the Namespace field if non-nil, zero value otherwise.

### GetNamespaceOk

`func (o *ServicesDatabaseConnectionInfo) GetNamespaceOk() (*string, bool)`

GetNamespaceOk returns a tuple with the Namespace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespace

`func (o *ServicesDatabaseConnectionInfo) SetNamespace(v string)`

SetNamespace sets Namespace field to given value.

### HasNamespace

`func (o *ServicesDatabaseConnectionInfo) HasNamespace() bool`

HasNamespace returns a boolean if a field has been set.

### GetPassword

`func (o *ServicesDatabaseConnectionInfo) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *ServicesDatabaseConnectionInfo) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *ServicesDatabaseConnectionInfo) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *ServicesDatabaseConnectionInfo) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### GetPasswordSource

`func (o *ServicesDatabaseConnectionInfo) GetPasswordSource() ServicesDatabasePasswordSource`

GetPasswordSource returns the PasswordSource field if non-nil, zero value otherwise.

### GetPasswordSourceOk

`func (o *ServicesDatabaseConnectionInfo) GetPasswordSourceOk() (*ServicesDatabasePasswordSource, bool)`

GetPasswordSourceOk returns a tuple with the PasswordSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPasswordSource

`func (o *ServicesDatabaseConnectionInfo) SetPasswordSource(v ServicesDatabasePasswordSource)`

SetPasswordSource sets PasswordSource field to given value.

### HasPasswordSource

`func (o *ServicesDatabaseConnectionInfo) HasPasswordSource() bool`

HasPasswordSource returns a boolean if a field has been set.

### GetPort

`func (o *ServicesDatabaseConnectionInfo) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *ServicesDatabaseConnectionInfo) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *ServicesDatabaseConnectionInfo) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *ServicesDatabaseConnectionInfo) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetPrimaryHost

`func (o *ServicesDatabaseConnectionInfo) GetPrimaryHost() string`

GetPrimaryHost returns the PrimaryHost field if non-nil, zero value otherwise.

### GetPrimaryHostOk

`func (o *ServicesDatabaseConnectionInfo) GetPrimaryHostOk() (*string, bool)`

GetPrimaryHostOk returns a tuple with the PrimaryHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimaryHost

`func (o *ServicesDatabaseConnectionInfo) SetPrimaryHost(v string)`

SetPrimaryHost sets PrimaryHost field to given value.

### HasPrimaryHost

`func (o *ServicesDatabaseConnectionInfo) HasPrimaryHost() bool`

HasPrimaryHost returns a boolean if a field has been set.

### GetProbeCheckedAt

`func (o *ServicesDatabaseConnectionInfo) GetProbeCheckedAt() string`

GetProbeCheckedAt returns the ProbeCheckedAt field if non-nil, zero value otherwise.

### GetProbeCheckedAtOk

`func (o *ServicesDatabaseConnectionInfo) GetProbeCheckedAtOk() (*string, bool)`

GetProbeCheckedAtOk returns a tuple with the ProbeCheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeCheckedAt

`func (o *ServicesDatabaseConnectionInfo) SetProbeCheckedAt(v string)`

SetProbeCheckedAt sets ProbeCheckedAt field to given value.

### HasProbeCheckedAt

`func (o *ServicesDatabaseConnectionInfo) HasProbeCheckedAt() bool`

HasProbeCheckedAt returns a boolean if a field has been set.

### GetProbeLine

`func (o *ServicesDatabaseConnectionInfo) GetProbeLine() string`

GetProbeLine returns the ProbeLine field if non-nil, zero value otherwise.

### GetProbeLineOk

`func (o *ServicesDatabaseConnectionInfo) GetProbeLineOk() (*string, bool)`

GetProbeLineOk returns a tuple with the ProbeLine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeLine

`func (o *ServicesDatabaseConnectionInfo) SetProbeLine(v string)`

SetProbeLine sets ProbeLine field to given value.

### HasProbeLine

`func (o *ServicesDatabaseConnectionInfo) HasProbeLine() bool`

HasProbeLine returns a boolean if a field has been set.

### GetProbeReason

`func (o *ServicesDatabaseConnectionInfo) GetProbeReason() string`

GetProbeReason returns the ProbeReason field if non-nil, zero value otherwise.

### GetProbeReasonOk

`func (o *ServicesDatabaseConnectionInfo) GetProbeReasonOk() (*string, bool)`

GetProbeReasonOk returns a tuple with the ProbeReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeReason

`func (o *ServicesDatabaseConnectionInfo) SetProbeReason(v string)`

SetProbeReason sets ProbeReason field to given value.

### HasProbeReason

`func (o *ServicesDatabaseConnectionInfo) HasProbeReason() bool`

HasProbeReason returns a boolean if a field has been set.

### GetProbeStatus

`func (o *ServicesDatabaseConnectionInfo) GetProbeStatus() string`

GetProbeStatus returns the ProbeStatus field if non-nil, zero value otherwise.

### GetProbeStatusOk

`func (o *ServicesDatabaseConnectionInfo) GetProbeStatusOk() (*string, bool)`

GetProbeStatusOk returns a tuple with the ProbeStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeStatus

`func (o *ServicesDatabaseConnectionInfo) SetProbeStatus(v string)`

SetProbeStatus sets ProbeStatus field to given value.

### HasProbeStatus

`func (o *ServicesDatabaseConnectionInfo) HasProbeStatus() bool`

HasProbeStatus returns a boolean if a field has been set.

### GetProbeTls

`func (o *ServicesDatabaseConnectionInfo) GetProbeTls() string`

GetProbeTls returns the ProbeTls field if non-nil, zero value otherwise.

### GetProbeTlsOk

`func (o *ServicesDatabaseConnectionInfo) GetProbeTlsOk() (*string, bool)`

GetProbeTlsOk returns a tuple with the ProbeTls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeTls

`func (o *ServicesDatabaseConnectionInfo) SetProbeTls(v string)`

SetProbeTls sets ProbeTls field to given value.

### HasProbeTls

`func (o *ServicesDatabaseConnectionInfo) HasProbeTls() bool`

HasProbeTls returns a boolean if a field has been set.

### GetPublicHost

`func (o *ServicesDatabaseConnectionInfo) GetPublicHost() string`

GetPublicHost returns the PublicHost field if non-nil, zero value otherwise.

### GetPublicHostOk

`func (o *ServicesDatabaseConnectionInfo) GetPublicHostOk() (*string, bool)`

GetPublicHostOk returns a tuple with the PublicHost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicHost

`func (o *ServicesDatabaseConnectionInfo) SetPublicHost(v string)`

SetPublicHost sets PublicHost field to given value.

### HasPublicHost

`func (o *ServicesDatabaseConnectionInfo) HasPublicHost() bool`

HasPublicHost returns a boolean if a field has been set.

### GetPublicPort

`func (o *ServicesDatabaseConnectionInfo) GetPublicPort() int32`

GetPublicPort returns the PublicPort field if non-nil, zero value otherwise.

### GetPublicPortOk

`func (o *ServicesDatabaseConnectionInfo) GetPublicPortOk() (*int32, bool)`

GetPublicPortOk returns a tuple with the PublicPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicPort

`func (o *ServicesDatabaseConnectionInfo) SetPublicPort(v int32)`

SetPublicPort sets PublicPort field to given value.

### HasPublicPort

`func (o *ServicesDatabaseConnectionInfo) HasPublicPort() bool`

HasPublicPort returns a boolean if a field has been set.

### GetReplicaHosts

`func (o *ServicesDatabaseConnectionInfo) GetReplicaHosts() []string`

GetReplicaHosts returns the ReplicaHosts field if non-nil, zero value otherwise.

### GetReplicaHostsOk

`func (o *ServicesDatabaseConnectionInfo) GetReplicaHostsOk() (*[]string, bool)`

GetReplicaHostsOk returns a tuple with the ReplicaHosts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplicaHosts

`func (o *ServicesDatabaseConnectionInfo) SetReplicaHosts(v []string)`

SetReplicaHosts sets ReplicaHosts field to given value.

### HasReplicaHosts

`func (o *ServicesDatabaseConnectionInfo) HasReplicaHosts() bool`

HasReplicaHosts returns a boolean if a field has been set.

### GetSecretName

`func (o *ServicesDatabaseConnectionInfo) GetSecretName() string`

GetSecretName returns the SecretName field if non-nil, zero value otherwise.

### GetSecretNameOk

`func (o *ServicesDatabaseConnectionInfo) GetSecretNameOk() (*string, bool)`

GetSecretNameOk returns a tuple with the SecretName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecretName

`func (o *ServicesDatabaseConnectionInfo) SetSecretName(v string)`

SetSecretName sets SecretName field to given value.

### HasSecretName

`func (o *ServicesDatabaseConnectionInfo) HasSecretName() bool`

HasSecretName returns a boolean if a field has been set.

### GetServiceEndpoint

`func (o *ServicesDatabaseConnectionInfo) GetServiceEndpoint() string`

GetServiceEndpoint returns the ServiceEndpoint field if non-nil, zero value otherwise.

### GetServiceEndpointOk

`func (o *ServicesDatabaseConnectionInfo) GetServiceEndpointOk() (*string, bool)`

GetServiceEndpointOk returns a tuple with the ServiceEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceEndpoint

`func (o *ServicesDatabaseConnectionInfo) SetServiceEndpoint(v string)`

SetServiceEndpoint sets ServiceEndpoint field to given value.

### HasServiceEndpoint

`func (o *ServicesDatabaseConnectionInfo) HasServiceEndpoint() bool`

HasServiceEndpoint returns a boolean if a field has been set.

### GetUsername

`func (o *ServicesDatabaseConnectionInfo) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *ServicesDatabaseConnectionInfo) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *ServicesDatabaseConnectionInfo) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *ServicesDatabaseConnectionInfo) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


