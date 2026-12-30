# HandlersMemberWithProjects

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssignedProjects** | Pointer to [**[]HandlersAssignedProject**](HandlersAssignedProject.md) |  | [optional] 
**CreatedAt** | Pointer to **string** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**IsDefault** | Pointer to **bool** | IsDefault marks this membership as the user&#39;s default org pointer (ADR-067 Decision 2). Exactly one is_default&#x3D;TRUE owner Membership may exist per user, enforced by the partial unique index idx_memberships_one_default_per_user. The default org is sticky: it cannot be deleted (Story 74.8) or transferred away (Story 74.10). | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**OrgId** | Pointer to **int32** |  | [optional] 
**Role** | Pointer to **string** |  | [optional] 
**Scope** | Pointer to **string** | \&quot;org\&quot; (org-wide) or \&quot;project\&quot; (project-scoped) | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 
**UserId** | Pointer to **int32** |  | [optional] 

## Methods

### NewHandlersMemberWithProjects

`func NewHandlersMemberWithProjects() *HandlersMemberWithProjects`

NewHandlersMemberWithProjects instantiates a new HandlersMemberWithProjects object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersMemberWithProjectsWithDefaults

`func NewHandlersMemberWithProjectsWithDefaults() *HandlersMemberWithProjects`

NewHandlersMemberWithProjectsWithDefaults instantiates a new HandlersMemberWithProjects object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignedProjects

`func (o *HandlersMemberWithProjects) GetAssignedProjects() []HandlersAssignedProject`

GetAssignedProjects returns the AssignedProjects field if non-nil, zero value otherwise.

### GetAssignedProjectsOk

`func (o *HandlersMemberWithProjects) GetAssignedProjectsOk() (*[]HandlersAssignedProject, bool)`

GetAssignedProjectsOk returns a tuple with the AssignedProjects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignedProjects

`func (o *HandlersMemberWithProjects) SetAssignedProjects(v []HandlersAssignedProject)`

SetAssignedProjects sets AssignedProjects field to given value.

### HasAssignedProjects

`func (o *HandlersMemberWithProjects) HasAssignedProjects() bool`

HasAssignedProjects returns a boolean if a field has been set.

### GetCreatedAt

`func (o *HandlersMemberWithProjects) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HandlersMemberWithProjects) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HandlersMemberWithProjects) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HandlersMemberWithProjects) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetEmail

`func (o *HandlersMemberWithProjects) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *HandlersMemberWithProjects) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *HandlersMemberWithProjects) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *HandlersMemberWithProjects) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetId

`func (o *HandlersMemberWithProjects) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *HandlersMemberWithProjects) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *HandlersMemberWithProjects) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *HandlersMemberWithProjects) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIsDefault

`func (o *HandlersMemberWithProjects) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *HandlersMemberWithProjects) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *HandlersMemberWithProjects) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *HandlersMemberWithProjects) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.

### GetName

`func (o *HandlersMemberWithProjects) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HandlersMemberWithProjects) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HandlersMemberWithProjects) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *HandlersMemberWithProjects) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrgId

`func (o *HandlersMemberWithProjects) GetOrgId() int32`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *HandlersMemberWithProjects) GetOrgIdOk() (*int32, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *HandlersMemberWithProjects) SetOrgId(v int32)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *HandlersMemberWithProjects) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetRole

`func (o *HandlersMemberWithProjects) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *HandlersMemberWithProjects) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *HandlersMemberWithProjects) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *HandlersMemberWithProjects) HasRole() bool`

HasRole returns a boolean if a field has been set.

### GetScope

`func (o *HandlersMemberWithProjects) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *HandlersMemberWithProjects) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *HandlersMemberWithProjects) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *HandlersMemberWithProjects) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *HandlersMemberWithProjects) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *HandlersMemberWithProjects) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *HandlersMemberWithProjects) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *HandlersMemberWithProjects) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUserId

`func (o *HandlersMemberWithProjects) GetUserId() int32`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *HandlersMemberWithProjects) GetUserIdOk() (*int32, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *HandlersMemberWithProjects) SetUserId(v int32)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *HandlersMemberWithProjects) HasUserId() bool`

HasUserId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


