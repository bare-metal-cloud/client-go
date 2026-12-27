# HandlersAppEnvironmentBindingView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bound** | Pointer to **bool** |  | [optional] 
**Component** | Pointer to **string** |  | [optional] 
**Env** | Pointer to **string** |  | [optional] 
**Escrow** | Pointer to **string** |  | [optional] 
**Note** | Pointer to **string** | Note explains why an install that holds a binding answers not bound — the stale pre-fix binding whose value sits in a slot the app no longer reads (BAR-17184). Empty on a healthy view. | [optional] 
**Secret** | Pointer to [**HandlersAppEnvironmentSecretView**](HandlersAppEnvironmentSecretView.md) |  | [optional] 

## Methods

### NewHandlersAppEnvironmentBindingView

`func NewHandlersAppEnvironmentBindingView() *HandlersAppEnvironmentBindingView`

NewHandlersAppEnvironmentBindingView instantiates a new HandlersAppEnvironmentBindingView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersAppEnvironmentBindingViewWithDefaults

`func NewHandlersAppEnvironmentBindingViewWithDefaults() *HandlersAppEnvironmentBindingView`

NewHandlersAppEnvironmentBindingViewWithDefaults instantiates a new HandlersAppEnvironmentBindingView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBound

`func (o *HandlersAppEnvironmentBindingView) GetBound() bool`

GetBound returns the Bound field if non-nil, zero value otherwise.

### GetBoundOk

`func (o *HandlersAppEnvironmentBindingView) GetBoundOk() (*bool, bool)`

GetBoundOk returns a tuple with the Bound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBound

`func (o *HandlersAppEnvironmentBindingView) SetBound(v bool)`

SetBound sets Bound field to given value.

### HasBound

`func (o *HandlersAppEnvironmentBindingView) HasBound() bool`

HasBound returns a boolean if a field has been set.

### GetComponent

`func (o *HandlersAppEnvironmentBindingView) GetComponent() string`

GetComponent returns the Component field if non-nil, zero value otherwise.

### GetComponentOk

`func (o *HandlersAppEnvironmentBindingView) GetComponentOk() (*string, bool)`

GetComponentOk returns a tuple with the Component field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponent

`func (o *HandlersAppEnvironmentBindingView) SetComponent(v string)`

SetComponent sets Component field to given value.

### HasComponent

`func (o *HandlersAppEnvironmentBindingView) HasComponent() bool`

HasComponent returns a boolean if a field has been set.

### GetEnv

`func (o *HandlersAppEnvironmentBindingView) GetEnv() string`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *HandlersAppEnvironmentBindingView) GetEnvOk() (*string, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *HandlersAppEnvironmentBindingView) SetEnv(v string)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *HandlersAppEnvironmentBindingView) HasEnv() bool`

HasEnv returns a boolean if a field has been set.

### GetEscrow

`func (o *HandlersAppEnvironmentBindingView) GetEscrow() string`

GetEscrow returns the Escrow field if non-nil, zero value otherwise.

### GetEscrowOk

`func (o *HandlersAppEnvironmentBindingView) GetEscrowOk() (*string, bool)`

GetEscrowOk returns a tuple with the Escrow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEscrow

`func (o *HandlersAppEnvironmentBindingView) SetEscrow(v string)`

SetEscrow sets Escrow field to given value.

### HasEscrow

`func (o *HandlersAppEnvironmentBindingView) HasEscrow() bool`

HasEscrow returns a boolean if a field has been set.

### GetNote

`func (o *HandlersAppEnvironmentBindingView) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *HandlersAppEnvironmentBindingView) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *HandlersAppEnvironmentBindingView) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *HandlersAppEnvironmentBindingView) HasNote() bool`

HasNote returns a boolean if a field has been set.

### GetSecret

`func (o *HandlersAppEnvironmentBindingView) GetSecret() HandlersAppEnvironmentSecretView`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *HandlersAppEnvironmentBindingView) GetSecretOk() (*HandlersAppEnvironmentSecretView, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *HandlersAppEnvironmentBindingView) SetSecret(v HandlersAppEnvironmentSecretView)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *HandlersAppEnvironmentBindingView) HasSecret() bool`

HasSecret returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


