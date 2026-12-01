# HandlersCreateOrganizationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**PasswordSlot** | Pointer to **string** |  | [optional] 
**RecoveryAcknowledged** | Pointer to **bool** |  | [optional] 
**RecoveryKeyFingerprint** | Pointer to **string** |  | [optional] 
**RecoverySalt** | Pointer to **string** |  | [optional] 
**RecoverySlot** | Pointer to **string** |  | [optional] 
**Slug** | Pointer to **string** |  | [optional] 
**VaultKey** | Pointer to **string** | vault_key was the TRANSITIONAL raw-key transit #4026 documented; #4027 retires it (D2): the server never receives the vault key. A request carrying it is refused (400) so a stale client cannot silently downgrade the trust position. | [optional] 
**VaultPassword** | Pointer to **string** |  | [optional] 
**VaultSalt** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersCreateOrganizationRequest

`func NewHandlersCreateOrganizationRequest() *HandlersCreateOrganizationRequest`

NewHandlersCreateOrganizationRequest instantiates a new HandlersCreateOrganizationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersCreateOrganizationRequestWithDefaults

`func NewHandlersCreateOrganizationRequestWithDefaults() *HandlersCreateOrganizationRequest`

NewHandlersCreateOrganizationRequestWithDefaults instantiates a new HandlersCreateOrganizationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *HandlersCreateOrganizationRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HandlersCreateOrganizationRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HandlersCreateOrganizationRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HandlersCreateOrganizationRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPasswordSlot

`func (o *HandlersCreateOrganizationRequest) GetPasswordSlot() string`

GetPasswordSlot returns the PasswordSlot field if non-nil, zero value otherwise.

### GetPasswordSlotOk

`func (o *HandlersCreateOrganizationRequest) GetPasswordSlotOk() (*string, bool)`

GetPasswordSlotOk returns a tuple with the PasswordSlot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPasswordSlot

`func (o *HandlersCreateOrganizationRequest) SetPasswordSlot(v string)`

SetPasswordSlot sets PasswordSlot field to given value.

### HasPasswordSlot

`func (o *HandlersCreateOrganizationRequest) HasPasswordSlot() bool`

HasPasswordSlot returns a boolean if a field has been set.

### GetRecoveryAcknowledged

`func (o *HandlersCreateOrganizationRequest) GetRecoveryAcknowledged() bool`

GetRecoveryAcknowledged returns the RecoveryAcknowledged field if non-nil, zero value otherwise.

### GetRecoveryAcknowledgedOk

`func (o *HandlersCreateOrganizationRequest) GetRecoveryAcknowledgedOk() (*bool, bool)`

GetRecoveryAcknowledgedOk returns a tuple with the RecoveryAcknowledged field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecoveryAcknowledged

`func (o *HandlersCreateOrganizationRequest) SetRecoveryAcknowledged(v bool)`

SetRecoveryAcknowledged sets RecoveryAcknowledged field to given value.

### HasRecoveryAcknowledged

`func (o *HandlersCreateOrganizationRequest) HasRecoveryAcknowledged() bool`

HasRecoveryAcknowledged returns a boolean if a field has been set.

### GetRecoveryKeyFingerprint

`func (o *HandlersCreateOrganizationRequest) GetRecoveryKeyFingerprint() string`

GetRecoveryKeyFingerprint returns the RecoveryKeyFingerprint field if non-nil, zero value otherwise.

### GetRecoveryKeyFingerprintOk

`func (o *HandlersCreateOrganizationRequest) GetRecoveryKeyFingerprintOk() (*string, bool)`

GetRecoveryKeyFingerprintOk returns a tuple with the RecoveryKeyFingerprint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecoveryKeyFingerprint

`func (o *HandlersCreateOrganizationRequest) SetRecoveryKeyFingerprint(v string)`

SetRecoveryKeyFingerprint sets RecoveryKeyFingerprint field to given value.

### HasRecoveryKeyFingerprint

`func (o *HandlersCreateOrganizationRequest) HasRecoveryKeyFingerprint() bool`

HasRecoveryKeyFingerprint returns a boolean if a field has been set.

### GetRecoverySalt

`func (o *HandlersCreateOrganizationRequest) GetRecoverySalt() string`

GetRecoverySalt returns the RecoverySalt field if non-nil, zero value otherwise.

### GetRecoverySaltOk

`func (o *HandlersCreateOrganizationRequest) GetRecoverySaltOk() (*string, bool)`

GetRecoverySaltOk returns a tuple with the RecoverySalt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecoverySalt

`func (o *HandlersCreateOrganizationRequest) SetRecoverySalt(v string)`

SetRecoverySalt sets RecoverySalt field to given value.

### HasRecoverySalt

`func (o *HandlersCreateOrganizationRequest) HasRecoverySalt() bool`

HasRecoverySalt returns a boolean if a field has been set.

### GetRecoverySlot

`func (o *HandlersCreateOrganizationRequest) GetRecoverySlot() string`

GetRecoverySlot returns the RecoverySlot field if non-nil, zero value otherwise.

### GetRecoverySlotOk

`func (o *HandlersCreateOrganizationRequest) GetRecoverySlotOk() (*string, bool)`

GetRecoverySlotOk returns a tuple with the RecoverySlot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecoverySlot

`func (o *HandlersCreateOrganizationRequest) SetRecoverySlot(v string)`

SetRecoverySlot sets RecoverySlot field to given value.

### HasRecoverySlot

`func (o *HandlersCreateOrganizationRequest) HasRecoverySlot() bool`

HasRecoverySlot returns a boolean if a field has been set.

### GetSlug

`func (o *HandlersCreateOrganizationRequest) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *HandlersCreateOrganizationRequest) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *HandlersCreateOrganizationRequest) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *HandlersCreateOrganizationRequest) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetVaultKey

`func (o *HandlersCreateOrganizationRequest) GetVaultKey() string`

GetVaultKey returns the VaultKey field if non-nil, zero value otherwise.

### GetVaultKeyOk

`func (o *HandlersCreateOrganizationRequest) GetVaultKeyOk() (*string, bool)`

GetVaultKeyOk returns a tuple with the VaultKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultKey

`func (o *HandlersCreateOrganizationRequest) SetVaultKey(v string)`

SetVaultKey sets VaultKey field to given value.

### HasVaultKey

`func (o *HandlersCreateOrganizationRequest) HasVaultKey() bool`

HasVaultKey returns a boolean if a field has been set.

### GetVaultPassword

`func (o *HandlersCreateOrganizationRequest) GetVaultPassword() string`

GetVaultPassword returns the VaultPassword field if non-nil, zero value otherwise.

### GetVaultPasswordOk

`func (o *HandlersCreateOrganizationRequest) GetVaultPasswordOk() (*string, bool)`

GetVaultPasswordOk returns a tuple with the VaultPassword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultPassword

`func (o *HandlersCreateOrganizationRequest) SetVaultPassword(v string)`

SetVaultPassword sets VaultPassword field to given value.

### HasVaultPassword

`func (o *HandlersCreateOrganizationRequest) HasVaultPassword() bool`

HasVaultPassword returns a boolean if a field has been set.

### GetVaultSalt

`func (o *HandlersCreateOrganizationRequest) GetVaultSalt() string`

GetVaultSalt returns the VaultSalt field if non-nil, zero value otherwise.

### GetVaultSaltOk

`func (o *HandlersCreateOrganizationRequest) GetVaultSaltOk() (*string, bool)`

GetVaultSaltOk returns a tuple with the VaultSalt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultSalt

`func (o *HandlersCreateOrganizationRequest) SetVaultSalt(v string)`

SetVaultSalt sets VaultSalt field to given value.

### HasVaultSalt

`func (o *HandlersCreateOrganizationRequest) HasVaultSalt() bool`

HasVaultSalt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


