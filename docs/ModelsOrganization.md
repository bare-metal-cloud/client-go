# ModelsOrganization

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **int32** |  | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**Memberships** | Pointer to [**[]ModelsMembership**](ModelsMembership.md) |  | [optional] 
**Name** | Pointer to **string** | Name carries an index for Story 147.4 (GH #2584): the cross-org Customers explorer searches org name, and the AC pins every search path as indexed (org name, organizations.slug, user email). | [optional] 
**Projects** | Pointer to [**[]ModelsProject**](ModelsProject.md) |  | [optional] 
**Slug** | Pointer to **string** |  | [optional] 
**SudoWindowSeconds** | Pointer to **int32** | SudoWindowSeconds is the org&#39;s sudo-mode re-verification window in seconds (Story 123-1, Epic 123 / ADR-081 D4). NOT NULL DEFAULT 300 (migration 000044); BeforeSave rejects values outside [MinSudoWindowSeconds, MaxSudoWindowSeconds] and the schema CHECK chk_organizations_sudo_window_range backstops it. Serialized in the base org JSON (the org GET surface) so the FE can show the setting. | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 
**UsageMeasurement** | Pointer to **bool** | UsageMeasurement is the org&#39;s S3 usage-measurement toggle (ADR-107 D3, BAR-5685). NOT NULL DEFAULT true: measurement is on unless the org turns it off. With the field zero-valued on insert, the GORM default tag defers to the column DEFAULT — matching the goose mirror migration byte for byte. | [optional] 

## Methods

### NewModelsOrganization

`func NewModelsOrganization() *ModelsOrganization`

NewModelsOrganization instantiates a new ModelsOrganization object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModelsOrganizationWithDefaults

`func NewModelsOrganizationWithDefaults() *ModelsOrganization`

NewModelsOrganizationWithDefaults instantiates a new ModelsOrganization object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *ModelsOrganization) GetAccountId() int32`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *ModelsOrganization) GetAccountIdOk() (*int32, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *ModelsOrganization) SetAccountId(v int32)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *ModelsOrganization) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ModelsOrganization) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ModelsOrganization) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ModelsOrganization) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ModelsOrganization) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetId

`func (o *ModelsOrganization) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ModelsOrganization) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ModelsOrganization) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *ModelsOrganization) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMemberships

`func (o *ModelsOrganization) GetMemberships() []ModelsMembership`

GetMemberships returns the Memberships field if non-nil, zero value otherwise.

### GetMembershipsOk

`func (o *ModelsOrganization) GetMembershipsOk() (*[]ModelsMembership, bool)`

GetMembershipsOk returns a tuple with the Memberships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemberships

`func (o *ModelsOrganization) SetMemberships(v []ModelsMembership)`

SetMemberships sets Memberships field to given value.

### HasMemberships

`func (o *ModelsOrganization) HasMemberships() bool`

HasMemberships returns a boolean if a field has been set.

### GetName

`func (o *ModelsOrganization) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ModelsOrganization) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ModelsOrganization) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ModelsOrganization) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProjects

`func (o *ModelsOrganization) GetProjects() []ModelsProject`

GetProjects returns the Projects field if non-nil, zero value otherwise.

### GetProjectsOk

`func (o *ModelsOrganization) GetProjectsOk() (*[]ModelsProject, bool)`

GetProjectsOk returns a tuple with the Projects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjects

`func (o *ModelsOrganization) SetProjects(v []ModelsProject)`

SetProjects sets Projects field to given value.

### HasProjects

`func (o *ModelsOrganization) HasProjects() bool`

HasProjects returns a boolean if a field has been set.

### GetSlug

`func (o *ModelsOrganization) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *ModelsOrganization) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *ModelsOrganization) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *ModelsOrganization) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetSudoWindowSeconds

`func (o *ModelsOrganization) GetSudoWindowSeconds() int32`

GetSudoWindowSeconds returns the SudoWindowSeconds field if non-nil, zero value otherwise.

### GetSudoWindowSecondsOk

`func (o *ModelsOrganization) GetSudoWindowSecondsOk() (*int32, bool)`

GetSudoWindowSecondsOk returns a tuple with the SudoWindowSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSudoWindowSeconds

`func (o *ModelsOrganization) SetSudoWindowSeconds(v int32)`

SetSudoWindowSeconds sets SudoWindowSeconds field to given value.

### HasSudoWindowSeconds

`func (o *ModelsOrganization) HasSudoWindowSeconds() bool`

HasSudoWindowSeconds returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ModelsOrganization) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ModelsOrganization) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ModelsOrganization) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ModelsOrganization) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUsageMeasurement

`func (o *ModelsOrganization) GetUsageMeasurement() bool`

GetUsageMeasurement returns the UsageMeasurement field if non-nil, zero value otherwise.

### GetUsageMeasurementOk

`func (o *ModelsOrganization) GetUsageMeasurementOk() (*bool, bool)`

GetUsageMeasurementOk returns a tuple with the UsageMeasurement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageMeasurement

`func (o *ModelsOrganization) SetUsageMeasurement(v bool)`

SetUsageMeasurement sets UsageMeasurement field to given value.

### HasUsageMeasurement

`func (o *ModelsOrganization) HasUsageMeasurement() bool`

HasUsageMeasurement returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


