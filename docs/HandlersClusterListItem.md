# HandlersClusterListItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Addons** | Pointer to **[]string** |  | [optional] 
**Adoption** | Pointer to **map[string]interface{}** |  | [optional] 
**Agent** | Pointer to [**HandlersClusterListAgent**](HandlersClusterListAgent.md) |  | [optional] 
**Backup** | Pointer to [**HandlersClusterListBackup**](HandlersClusterListBackup.md) |  | [optional] 
**Conditions** | Pointer to [**[]HandlersClusterListCondition**](HandlersClusterListCondition.md) |  | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**ExpiresAt** | Pointer to **string** |  | [optional] 
**HelmCommand** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **string** | real rows: decimal cluster id; pending rows: \&quot;pending-&lt;token&gt;\&quot; | [optional] 
**InFlightOperation** | Pointer to [**ServicesInFlightOperation**](ServicesInFlightOperation.md) |  | [optional] 
**InstallProgress** | Pointer to **int32** |  | [optional] 
**InstallStatus** | Pointer to **string** |  | [optional] 
**InstallStep** | Pointer to **string** |  | [optional] 
**IsPending** | Pointer to **bool** |  | [optional] 
**KubectlCommand** | Pointer to **string** |  | [optional] 
**ManifestUrl** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**NodeCount** | Pointer to **int32** |  | [optional] 
**OperationGeneration** | Pointer to **int32** |  | [optional] 
**OrgId** | Pointer to **int32** |  | [optional] 
**Origin** | Pointer to **string** |  | [optional] 
**Provider** | Pointer to **string** |  | [optional] 
**RecoveryActions** | Pointer to [**[]ServicesRecoveryAction**](ServicesRecoveryAction.md) |  | [optional] 
**RegistrationToken** | Pointer to **string** | Pending-regToken-row fields (absent on real rows). | [optional] 
**Stack** | Pointer to **string** | pending rows send \&quot;\&quot; | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**StatusSince** | Pointer to **string** |  | [optional] 
**SubStatus** | Pointer to **string** |  | [optional] 
**Tier** | Pointer to **string** |  | [optional] 
**UpdatedAt** | Pointer to **string** | Real-cluster-row fields (absent on pending rows). | [optional] 
**Version** | Pointer to **string** | pending rows send \&quot;\&quot; | [optional] 

## Methods

### NewHandlersClusterListItem

`func NewHandlersClusterListItem() *HandlersClusterListItem`

NewHandlersClusterListItem instantiates a new HandlersClusterListItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersClusterListItemWithDefaults

`func NewHandlersClusterListItemWithDefaults() *HandlersClusterListItem`

NewHandlersClusterListItemWithDefaults instantiates a new HandlersClusterListItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddons

`func (o *HandlersClusterListItem) GetAddons() []string`

GetAddons returns the Addons field if non-nil, zero value otherwise.

### GetAddonsOk

`func (o *HandlersClusterListItem) GetAddonsOk() (*[]string, bool)`

GetAddonsOk returns a tuple with the Addons field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddons

`func (o *HandlersClusterListItem) SetAddons(v []string)`

SetAddons sets Addons field to given value.

### HasAddons

`func (o *HandlersClusterListItem) HasAddons() bool`

HasAddons returns a boolean if a field has been set.

### GetAdoption

`func (o *HandlersClusterListItem) GetAdoption() map[string]interface{}`

GetAdoption returns the Adoption field if non-nil, zero value otherwise.

### GetAdoptionOk

`func (o *HandlersClusterListItem) GetAdoptionOk() (*map[string]interface{}, bool)`

GetAdoptionOk returns a tuple with the Adoption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoption

`func (o *HandlersClusterListItem) SetAdoption(v map[string]interface{})`

SetAdoption sets Adoption field to given value.

### HasAdoption

`func (o *HandlersClusterListItem) HasAdoption() bool`

HasAdoption returns a boolean if a field has been set.

### GetAgent

`func (o *HandlersClusterListItem) GetAgent() HandlersClusterListAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *HandlersClusterListItem) GetAgentOk() (*HandlersClusterListAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *HandlersClusterListItem) SetAgent(v HandlersClusterListAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *HandlersClusterListItem) HasAgent() bool`

HasAgent returns a boolean if a field has been set.

### GetBackup

`func (o *HandlersClusterListItem) GetBackup() HandlersClusterListBackup`

GetBackup returns the Backup field if non-nil, zero value otherwise.

### GetBackupOk

`func (o *HandlersClusterListItem) GetBackupOk() (*HandlersClusterListBackup, bool)`

GetBackupOk returns a tuple with the Backup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackup

`func (o *HandlersClusterListItem) SetBackup(v HandlersClusterListBackup)`

SetBackup sets Backup field to given value.

### HasBackup

`func (o *HandlersClusterListItem) HasBackup() bool`

HasBackup returns a boolean if a field has been set.

### GetConditions

`func (o *HandlersClusterListItem) GetConditions() []HandlersClusterListCondition`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *HandlersClusterListItem) GetConditionsOk() (*[]HandlersClusterListCondition, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *HandlersClusterListItem) SetConditions(v []HandlersClusterListCondition)`

SetConditions sets Conditions field to given value.

### HasConditions

`func (o *HandlersClusterListItem) HasConditions() bool`

HasConditions returns a boolean if a field has been set.

### GetCreatedAt

`func (o *HandlersClusterListItem) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HandlersClusterListItem) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HandlersClusterListItem) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HandlersClusterListItem) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetExpiresAt

`func (o *HandlersClusterListItem) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *HandlersClusterListItem) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *HandlersClusterListItem) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *HandlersClusterListItem) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetHelmCommand

`func (o *HandlersClusterListItem) GetHelmCommand() string`

GetHelmCommand returns the HelmCommand field if non-nil, zero value otherwise.

### GetHelmCommandOk

`func (o *HandlersClusterListItem) GetHelmCommandOk() (*string, bool)`

GetHelmCommandOk returns a tuple with the HelmCommand field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHelmCommand

`func (o *HandlersClusterListItem) SetHelmCommand(v string)`

SetHelmCommand sets HelmCommand field to given value.

### HasHelmCommand

`func (o *HandlersClusterListItem) HasHelmCommand() bool`

HasHelmCommand returns a boolean if a field has been set.

### GetId

`func (o *HandlersClusterListItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *HandlersClusterListItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *HandlersClusterListItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *HandlersClusterListItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInFlightOperation

`func (o *HandlersClusterListItem) GetInFlightOperation() ServicesInFlightOperation`

GetInFlightOperation returns the InFlightOperation field if non-nil, zero value otherwise.

### GetInFlightOperationOk

`func (o *HandlersClusterListItem) GetInFlightOperationOk() (*ServicesInFlightOperation, bool)`

GetInFlightOperationOk returns a tuple with the InFlightOperation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInFlightOperation

`func (o *HandlersClusterListItem) SetInFlightOperation(v ServicesInFlightOperation)`

SetInFlightOperation sets InFlightOperation field to given value.

### HasInFlightOperation

`func (o *HandlersClusterListItem) HasInFlightOperation() bool`

HasInFlightOperation returns a boolean if a field has been set.

### GetInstallProgress

`func (o *HandlersClusterListItem) GetInstallProgress() int32`

GetInstallProgress returns the InstallProgress field if non-nil, zero value otherwise.

### GetInstallProgressOk

`func (o *HandlersClusterListItem) GetInstallProgressOk() (*int32, bool)`

GetInstallProgressOk returns a tuple with the InstallProgress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallProgress

`func (o *HandlersClusterListItem) SetInstallProgress(v int32)`

SetInstallProgress sets InstallProgress field to given value.

### HasInstallProgress

`func (o *HandlersClusterListItem) HasInstallProgress() bool`

HasInstallProgress returns a boolean if a field has been set.

### GetInstallStatus

`func (o *HandlersClusterListItem) GetInstallStatus() string`

GetInstallStatus returns the InstallStatus field if non-nil, zero value otherwise.

### GetInstallStatusOk

`func (o *HandlersClusterListItem) GetInstallStatusOk() (*string, bool)`

GetInstallStatusOk returns a tuple with the InstallStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallStatus

`func (o *HandlersClusterListItem) SetInstallStatus(v string)`

SetInstallStatus sets InstallStatus field to given value.

### HasInstallStatus

`func (o *HandlersClusterListItem) HasInstallStatus() bool`

HasInstallStatus returns a boolean if a field has been set.

### GetInstallStep

`func (o *HandlersClusterListItem) GetInstallStep() string`

GetInstallStep returns the InstallStep field if non-nil, zero value otherwise.

### GetInstallStepOk

`func (o *HandlersClusterListItem) GetInstallStepOk() (*string, bool)`

GetInstallStepOk returns a tuple with the InstallStep field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallStep

`func (o *HandlersClusterListItem) SetInstallStep(v string)`

SetInstallStep sets InstallStep field to given value.

### HasInstallStep

`func (o *HandlersClusterListItem) HasInstallStep() bool`

HasInstallStep returns a boolean if a field has been set.

### GetIsPending

`func (o *HandlersClusterListItem) GetIsPending() bool`

GetIsPending returns the IsPending field if non-nil, zero value otherwise.

### GetIsPendingOk

`func (o *HandlersClusterListItem) GetIsPendingOk() (*bool, bool)`

GetIsPendingOk returns a tuple with the IsPending field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPending

`func (o *HandlersClusterListItem) SetIsPending(v bool)`

SetIsPending sets IsPending field to given value.

### HasIsPending

`func (o *HandlersClusterListItem) HasIsPending() bool`

HasIsPending returns a boolean if a field has been set.

### GetKubectlCommand

`func (o *HandlersClusterListItem) GetKubectlCommand() string`

GetKubectlCommand returns the KubectlCommand field if non-nil, zero value otherwise.

### GetKubectlCommandOk

`func (o *HandlersClusterListItem) GetKubectlCommandOk() (*string, bool)`

GetKubectlCommandOk returns a tuple with the KubectlCommand field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKubectlCommand

`func (o *HandlersClusterListItem) SetKubectlCommand(v string)`

SetKubectlCommand sets KubectlCommand field to given value.

### HasKubectlCommand

`func (o *HandlersClusterListItem) HasKubectlCommand() bool`

HasKubectlCommand returns a boolean if a field has been set.

### GetManifestUrl

`func (o *HandlersClusterListItem) GetManifestUrl() string`

GetManifestUrl returns the ManifestUrl field if non-nil, zero value otherwise.

### GetManifestUrlOk

`func (o *HandlersClusterListItem) GetManifestUrlOk() (*string, bool)`

GetManifestUrlOk returns a tuple with the ManifestUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManifestUrl

`func (o *HandlersClusterListItem) SetManifestUrl(v string)`

SetManifestUrl sets ManifestUrl field to given value.

### HasManifestUrl

`func (o *HandlersClusterListItem) HasManifestUrl() bool`

HasManifestUrl returns a boolean if a field has been set.

### GetName

`func (o *HandlersClusterListItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HandlersClusterListItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HandlersClusterListItem) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HandlersClusterListItem) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNodeCount

`func (o *HandlersClusterListItem) GetNodeCount() int32`

GetNodeCount returns the NodeCount field if non-nil, zero value otherwise.

### GetNodeCountOk

`func (o *HandlersClusterListItem) GetNodeCountOk() (*int32, bool)`

GetNodeCountOk returns a tuple with the NodeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeCount

`func (o *HandlersClusterListItem) SetNodeCount(v int32)`

SetNodeCount sets NodeCount field to given value.

### HasNodeCount

`func (o *HandlersClusterListItem) HasNodeCount() bool`

HasNodeCount returns a boolean if a field has been set.

### GetOperationGeneration

`func (o *HandlersClusterListItem) GetOperationGeneration() int32`

GetOperationGeneration returns the OperationGeneration field if non-nil, zero value otherwise.

### GetOperationGenerationOk

`func (o *HandlersClusterListItem) GetOperationGenerationOk() (*int32, bool)`

GetOperationGenerationOk returns a tuple with the OperationGeneration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationGeneration

`func (o *HandlersClusterListItem) SetOperationGeneration(v int32)`

SetOperationGeneration sets OperationGeneration field to given value.

### HasOperationGeneration

`func (o *HandlersClusterListItem) HasOperationGeneration() bool`

HasOperationGeneration returns a boolean if a field has been set.

### GetOrgId

`func (o *HandlersClusterListItem) GetOrgId() int32`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *HandlersClusterListItem) GetOrgIdOk() (*int32, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *HandlersClusterListItem) SetOrgId(v int32)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *HandlersClusterListItem) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetOrigin

`func (o *HandlersClusterListItem) GetOrigin() string`

GetOrigin returns the Origin field if non-nil, zero value otherwise.

### GetOriginOk

`func (o *HandlersClusterListItem) GetOriginOk() (*string, bool)`

GetOriginOk returns a tuple with the Origin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrigin

`func (o *HandlersClusterListItem) SetOrigin(v string)`

SetOrigin sets Origin field to given value.

### HasOrigin

`func (o *HandlersClusterListItem) HasOrigin() bool`

HasOrigin returns a boolean if a field has been set.

### GetProvider

`func (o *HandlersClusterListItem) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *HandlersClusterListItem) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *HandlersClusterListItem) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *HandlersClusterListItem) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetRecoveryActions

`func (o *HandlersClusterListItem) GetRecoveryActions() []ServicesRecoveryAction`

GetRecoveryActions returns the RecoveryActions field if non-nil, zero value otherwise.

### GetRecoveryActionsOk

`func (o *HandlersClusterListItem) GetRecoveryActionsOk() (*[]ServicesRecoveryAction, bool)`

GetRecoveryActionsOk returns a tuple with the RecoveryActions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecoveryActions

`func (o *HandlersClusterListItem) SetRecoveryActions(v []ServicesRecoveryAction)`

SetRecoveryActions sets RecoveryActions field to given value.

### HasRecoveryActions

`func (o *HandlersClusterListItem) HasRecoveryActions() bool`

HasRecoveryActions returns a boolean if a field has been set.

### GetRegistrationToken

`func (o *HandlersClusterListItem) GetRegistrationToken() string`

GetRegistrationToken returns the RegistrationToken field if non-nil, zero value otherwise.

### GetRegistrationTokenOk

`func (o *HandlersClusterListItem) GetRegistrationTokenOk() (*string, bool)`

GetRegistrationTokenOk returns a tuple with the RegistrationToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationToken

`func (o *HandlersClusterListItem) SetRegistrationToken(v string)`

SetRegistrationToken sets RegistrationToken field to given value.

### HasRegistrationToken

`func (o *HandlersClusterListItem) HasRegistrationToken() bool`

HasRegistrationToken returns a boolean if a field has been set.

### GetStack

`func (o *HandlersClusterListItem) GetStack() string`

GetStack returns the Stack field if non-nil, zero value otherwise.

### GetStackOk

`func (o *HandlersClusterListItem) GetStackOk() (*string, bool)`

GetStackOk returns a tuple with the Stack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStack

`func (o *HandlersClusterListItem) SetStack(v string)`

SetStack sets Stack field to given value.

### HasStack

`func (o *HandlersClusterListItem) HasStack() bool`

HasStack returns a boolean if a field has been set.

### GetStatus

`func (o *HandlersClusterListItem) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HandlersClusterListItem) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HandlersClusterListItem) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *HandlersClusterListItem) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusSince

`func (o *HandlersClusterListItem) GetStatusSince() string`

GetStatusSince returns the StatusSince field if non-nil, zero value otherwise.

### GetStatusSinceOk

`func (o *HandlersClusterListItem) GetStatusSinceOk() (*string, bool)`

GetStatusSinceOk returns a tuple with the StatusSince field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusSince

`func (o *HandlersClusterListItem) SetStatusSince(v string)`

SetStatusSince sets StatusSince field to given value.

### HasStatusSince

`func (o *HandlersClusterListItem) HasStatusSince() bool`

HasStatusSince returns a boolean if a field has been set.

### GetSubStatus

`func (o *HandlersClusterListItem) GetSubStatus() string`

GetSubStatus returns the SubStatus field if non-nil, zero value otherwise.

### GetSubStatusOk

`func (o *HandlersClusterListItem) GetSubStatusOk() (*string, bool)`

GetSubStatusOk returns a tuple with the SubStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubStatus

`func (o *HandlersClusterListItem) SetSubStatus(v string)`

SetSubStatus sets SubStatus field to given value.

### HasSubStatus

`func (o *HandlersClusterListItem) HasSubStatus() bool`

HasSubStatus returns a boolean if a field has been set.

### GetTier

`func (o *HandlersClusterListItem) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *HandlersClusterListItem) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *HandlersClusterListItem) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *HandlersClusterListItem) HasTier() bool`

HasTier returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *HandlersClusterListItem) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *HandlersClusterListItem) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *HandlersClusterListItem) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *HandlersClusterListItem) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetVersion

`func (o *HandlersClusterListItem) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *HandlersClusterListItem) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *HandlersClusterListItem) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *HandlersClusterListItem) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


