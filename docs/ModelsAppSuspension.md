# ModelsAppSuspension

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | Pointer to **bool** | Active reports whether the suspension currently stands; a restore deactivates the row. | [optional] 
**Address** | Pointer to **string** | Address is the suspended app host (lowercase), set when Scope is address; empty for org suspensions. | [optional] 
**CreatedAt** | Pointer to **string** | CreatedAt is the suspend stamp. | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**OrgId** | Pointer to **int32** | OrgID is the suspended org (Scope&#x3D;org) or the best-effort owning org at suspend time (Scope&#x3D;address); nil when unknown. | [optional] 
**Reason** | Pointer to **string** | Reason is the staff decision note recorded at suspend time. | [optional] 
**RestoredAt** | Pointer to **string** | RestoredAt / RestoredReason are stamped by the restore action. | [optional] 
**RestoredReason** | Pointer to **string** |  | [optional] 
**Scope** | Pointer to **string** | Scope is address | org (see the scope vocabulary). | [optional] 
**StaffUserId** | Pointer to **int32** | StaffUserID is the staff user who suspended. | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewModelsAppSuspension

`func NewModelsAppSuspension() *ModelsAppSuspension`

NewModelsAppSuspension instantiates a new ModelsAppSuspension object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModelsAppSuspensionWithDefaults

`func NewModelsAppSuspensionWithDefaults() *ModelsAppSuspension`

NewModelsAppSuspensionWithDefaults instantiates a new ModelsAppSuspension object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *ModelsAppSuspension) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *ModelsAppSuspension) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *ModelsAppSuspension) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *ModelsAppSuspension) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetAddress

`func (o *ModelsAppSuspension) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *ModelsAppSuspension) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *ModelsAppSuspension) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *ModelsAppSuspension) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ModelsAppSuspension) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ModelsAppSuspension) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ModelsAppSuspension) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ModelsAppSuspension) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetId

`func (o *ModelsAppSuspension) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ModelsAppSuspension) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ModelsAppSuspension) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *ModelsAppSuspension) HasId() bool`

HasId returns a boolean if a field has been set.

### GetOrgId

`func (o *ModelsAppSuspension) GetOrgId() int32`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *ModelsAppSuspension) GetOrgIdOk() (*int32, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *ModelsAppSuspension) SetOrgId(v int32)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *ModelsAppSuspension) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetReason

`func (o *ModelsAppSuspension) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *ModelsAppSuspension) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *ModelsAppSuspension) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *ModelsAppSuspension) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetRestoredAt

`func (o *ModelsAppSuspension) GetRestoredAt() string`

GetRestoredAt returns the RestoredAt field if non-nil, zero value otherwise.

### GetRestoredAtOk

`func (o *ModelsAppSuspension) GetRestoredAtOk() (*string, bool)`

GetRestoredAtOk returns a tuple with the RestoredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestoredAt

`func (o *ModelsAppSuspension) SetRestoredAt(v string)`

SetRestoredAt sets RestoredAt field to given value.

### HasRestoredAt

`func (o *ModelsAppSuspension) HasRestoredAt() bool`

HasRestoredAt returns a boolean if a field has been set.

### GetRestoredReason

`func (o *ModelsAppSuspension) GetRestoredReason() string`

GetRestoredReason returns the RestoredReason field if non-nil, zero value otherwise.

### GetRestoredReasonOk

`func (o *ModelsAppSuspension) GetRestoredReasonOk() (*string, bool)`

GetRestoredReasonOk returns a tuple with the RestoredReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestoredReason

`func (o *ModelsAppSuspension) SetRestoredReason(v string)`

SetRestoredReason sets RestoredReason field to given value.

### HasRestoredReason

`func (o *ModelsAppSuspension) HasRestoredReason() bool`

HasRestoredReason returns a boolean if a field has been set.

### GetScope

`func (o *ModelsAppSuspension) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ModelsAppSuspension) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ModelsAppSuspension) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ModelsAppSuspension) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetStaffUserId

`func (o *ModelsAppSuspension) GetStaffUserId() int32`

GetStaffUserId returns the StaffUserId field if non-nil, zero value otherwise.

### GetStaffUserIdOk

`func (o *ModelsAppSuspension) GetStaffUserIdOk() (*int32, bool)`

GetStaffUserIdOk returns a tuple with the StaffUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaffUserId

`func (o *ModelsAppSuspension) SetStaffUserId(v int32)`

SetStaffUserId sets StaffUserId field to given value.

### HasStaffUserId

`func (o *ModelsAppSuspension) HasStaffUserId() bool`

HasStaffUserId returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ModelsAppSuspension) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ModelsAppSuspension) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ModelsAppSuspension) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ModelsAppSuspension) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


