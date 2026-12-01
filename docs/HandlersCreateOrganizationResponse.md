# HandlersCreateOrganizationResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountCreated** | Pointer to **bool** |  | [optional] 
**AccountId** | Pointer to **int32** |  | [optional] 
**DefaultProject** | Pointer to [**ModelsProject**](ModelsProject.md) |  | [optional] 
**Organization** | Pointer to [**ModelsOrganization**](ModelsOrganization.md) |  | [optional] 
**Role** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersCreateOrganizationResponse

`func NewHandlersCreateOrganizationResponse() *HandlersCreateOrganizationResponse`

NewHandlersCreateOrganizationResponse instantiates a new HandlersCreateOrganizationResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersCreateOrganizationResponseWithDefaults

`func NewHandlersCreateOrganizationResponseWithDefaults() *HandlersCreateOrganizationResponse`

NewHandlersCreateOrganizationResponseWithDefaults instantiates a new HandlersCreateOrganizationResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountCreated

`func (o *HandlersCreateOrganizationResponse) GetAccountCreated() bool`

GetAccountCreated returns the AccountCreated field if non-nil, zero value otherwise.

### GetAccountCreatedOk

`func (o *HandlersCreateOrganizationResponse) GetAccountCreatedOk() (*bool, bool)`

GetAccountCreatedOk returns a tuple with the AccountCreated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountCreated

`func (o *HandlersCreateOrganizationResponse) SetAccountCreated(v bool)`

SetAccountCreated sets AccountCreated field to given value.

### HasAccountCreated

`func (o *HandlersCreateOrganizationResponse) HasAccountCreated() bool`

HasAccountCreated returns a boolean if a field has been set.

### GetAccountId

`func (o *HandlersCreateOrganizationResponse) GetAccountId() int32`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *HandlersCreateOrganizationResponse) GetAccountIdOk() (*int32, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *HandlersCreateOrganizationResponse) SetAccountId(v int32)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *HandlersCreateOrganizationResponse) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### GetDefaultProject

`func (o *HandlersCreateOrganizationResponse) GetDefaultProject() ModelsProject`

GetDefaultProject returns the DefaultProject field if non-nil, zero value otherwise.

### GetDefaultProjectOk

`func (o *HandlersCreateOrganizationResponse) GetDefaultProjectOk() (*ModelsProject, bool)`

GetDefaultProjectOk returns a tuple with the DefaultProject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultProject

`func (o *HandlersCreateOrganizationResponse) SetDefaultProject(v ModelsProject)`

SetDefaultProject sets DefaultProject field to given value.

### HasDefaultProject

`func (o *HandlersCreateOrganizationResponse) HasDefaultProject() bool`

HasDefaultProject returns a boolean if a field has been set.

### GetOrganization

`func (o *HandlersCreateOrganizationResponse) GetOrganization() ModelsOrganization`

GetOrganization returns the Organization field if non-nil, zero value otherwise.

### GetOrganizationOk

`func (o *HandlersCreateOrganizationResponse) GetOrganizationOk() (*ModelsOrganization, bool)`

GetOrganizationOk returns a tuple with the Organization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganization

`func (o *HandlersCreateOrganizationResponse) SetOrganization(v ModelsOrganization)`

SetOrganization sets Organization field to given value.

### HasOrganization

`func (o *HandlersCreateOrganizationResponse) HasOrganization() bool`

HasOrganization returns a boolean if a field has been set.

### GetRole

`func (o *HandlersCreateOrganizationResponse) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *HandlersCreateOrganizationResponse) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *HandlersCreateOrganizationResponse) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *HandlersCreateOrganizationResponse) HasRole() bool`

HasRole returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


