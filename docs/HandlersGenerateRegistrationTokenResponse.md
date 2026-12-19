# HandlersGenerateRegistrationTokenResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClusterId** | Pointer to **string** |  | [optional] 
**ClusterName** | Pointer to **string** |  | [optional] 
**ClusterType** | Pointer to **string** |  | [optional] 
**ExpiresAt** | Pointer to **string** |  | [optional] 
**GuardEnrollment** | Pointer to **string** | GuardEnrollment (BAR-12758): \&quot;enrolled\&quot; when InstallCommand above carries the guard env on its sudo segment (the caller passed a public key), \&quot;absent\&quot; when one was not passed — the agent boots unenrolled and guarded operations refuse until the machine re-enrolls. Empty for kubernetes tokens (no install command, nothing to answer about). | [optional] 
**InstallCommand** | Pointer to **string** | InstallCommand is set for bare-metal/imported tokens (backend#5495): the console&#39;s install command for THIS token, server-rendered with the sha256 of the tailored script GET /agent/install.sh?token&#x3D;&lt;token&gt; serves. It downloads the script to a private temporary directory, checks the digest and refuses to run it on a mismatch. Empty for kubernetes tokens (that flow installs through the manifest URL). | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Provider** | Pointer to **string** |  | [optional] 
**Region** | Pointer to **string** |  | [optional] 
**Token** | Pointer to **string** |  | [optional] 
**VmId** | Pointer to **string** |  | [optional] 
**VmName** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersGenerateRegistrationTokenResponse

`func NewHandlersGenerateRegistrationTokenResponse() *HandlersGenerateRegistrationTokenResponse`

NewHandlersGenerateRegistrationTokenResponse instantiates a new HandlersGenerateRegistrationTokenResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersGenerateRegistrationTokenResponseWithDefaults

`func NewHandlersGenerateRegistrationTokenResponseWithDefaults() *HandlersGenerateRegistrationTokenResponse`

NewHandlersGenerateRegistrationTokenResponseWithDefaults instantiates a new HandlersGenerateRegistrationTokenResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClusterId

`func (o *HandlersGenerateRegistrationTokenResponse) GetClusterId() string`

GetClusterId returns the ClusterId field if non-nil, zero value otherwise.

### GetClusterIdOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetClusterIdOk() (*string, bool)`

GetClusterIdOk returns a tuple with the ClusterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterId

`func (o *HandlersGenerateRegistrationTokenResponse) SetClusterId(v string)`

SetClusterId sets ClusterId field to given value.

### HasClusterId

`func (o *HandlersGenerateRegistrationTokenResponse) HasClusterId() bool`

HasClusterId returns a boolean if a field has been set.

### GetClusterName

`func (o *HandlersGenerateRegistrationTokenResponse) GetClusterName() string`

GetClusterName returns the ClusterName field if non-nil, zero value otherwise.

### GetClusterNameOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetClusterNameOk() (*string, bool)`

GetClusterNameOk returns a tuple with the ClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterName

`func (o *HandlersGenerateRegistrationTokenResponse) SetClusterName(v string)`

SetClusterName sets ClusterName field to given value.

### HasClusterName

`func (o *HandlersGenerateRegistrationTokenResponse) HasClusterName() bool`

HasClusterName returns a boolean if a field has been set.

### GetClusterType

`func (o *HandlersGenerateRegistrationTokenResponse) GetClusterType() string`

GetClusterType returns the ClusterType field if non-nil, zero value otherwise.

### GetClusterTypeOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetClusterTypeOk() (*string, bool)`

GetClusterTypeOk returns a tuple with the ClusterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterType

`func (o *HandlersGenerateRegistrationTokenResponse) SetClusterType(v string)`

SetClusterType sets ClusterType field to given value.

### HasClusterType

`func (o *HandlersGenerateRegistrationTokenResponse) HasClusterType() bool`

HasClusterType returns a boolean if a field has been set.

### GetExpiresAt

`func (o *HandlersGenerateRegistrationTokenResponse) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *HandlersGenerateRegistrationTokenResponse) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *HandlersGenerateRegistrationTokenResponse) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### GetGuardEnrollment

`func (o *HandlersGenerateRegistrationTokenResponse) GetGuardEnrollment() string`

GetGuardEnrollment returns the GuardEnrollment field if non-nil, zero value otherwise.

### GetGuardEnrollmentOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetGuardEnrollmentOk() (*string, bool)`

GetGuardEnrollmentOk returns a tuple with the GuardEnrollment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardEnrollment

`func (o *HandlersGenerateRegistrationTokenResponse) SetGuardEnrollment(v string)`

SetGuardEnrollment sets GuardEnrollment field to given value.

### HasGuardEnrollment

`func (o *HandlersGenerateRegistrationTokenResponse) HasGuardEnrollment() bool`

HasGuardEnrollment returns a boolean if a field has been set.

### GetInstallCommand

`func (o *HandlersGenerateRegistrationTokenResponse) GetInstallCommand() string`

GetInstallCommand returns the InstallCommand field if non-nil, zero value otherwise.

### GetInstallCommandOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetInstallCommandOk() (*string, bool)`

GetInstallCommandOk returns a tuple with the InstallCommand field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallCommand

`func (o *HandlersGenerateRegistrationTokenResponse) SetInstallCommand(v string)`

SetInstallCommand sets InstallCommand field to given value.

### HasInstallCommand

`func (o *HandlersGenerateRegistrationTokenResponse) HasInstallCommand() bool`

HasInstallCommand returns a boolean if a field has been set.

### GetMessage

`func (o *HandlersGenerateRegistrationTokenResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *HandlersGenerateRegistrationTokenResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *HandlersGenerateRegistrationTokenResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetProvider

`func (o *HandlersGenerateRegistrationTokenResponse) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *HandlersGenerateRegistrationTokenResponse) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *HandlersGenerateRegistrationTokenResponse) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetRegion

`func (o *HandlersGenerateRegistrationTokenResponse) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *HandlersGenerateRegistrationTokenResponse) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *HandlersGenerateRegistrationTokenResponse) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetToken

`func (o *HandlersGenerateRegistrationTokenResponse) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *HandlersGenerateRegistrationTokenResponse) SetToken(v string)`

SetToken sets Token field to given value.

### HasToken

`func (o *HandlersGenerateRegistrationTokenResponse) HasToken() bool`

HasToken returns a boolean if a field has been set.

### GetVmId

`func (o *HandlersGenerateRegistrationTokenResponse) GetVmId() string`

GetVmId returns the VmId field if non-nil, zero value otherwise.

### GetVmIdOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetVmIdOk() (*string, bool)`

GetVmIdOk returns a tuple with the VmId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVmId

`func (o *HandlersGenerateRegistrationTokenResponse) SetVmId(v string)`

SetVmId sets VmId field to given value.

### HasVmId

`func (o *HandlersGenerateRegistrationTokenResponse) HasVmId() bool`

HasVmId returns a boolean if a field has been set.

### GetVmName

`func (o *HandlersGenerateRegistrationTokenResponse) GetVmName() string`

GetVmName returns the VmName field if non-nil, zero value otherwise.

### GetVmNameOk

`func (o *HandlersGenerateRegistrationTokenResponse) GetVmNameOk() (*string, bool)`

GetVmNameOk returns a tuple with the VmName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVmName

`func (o *HandlersGenerateRegistrationTokenResponse) SetVmName(v string)`

SetVmName sets VmName field to given value.

### HasVmName

`func (o *HandlersGenerateRegistrationTokenResponse) HasVmName() bool`

HasVmName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


