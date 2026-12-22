# HandlersAppEnvironmentSection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bindings** | Pointer to [**[]HandlersAppEnvironmentBindingView**](HandlersAppEnvironmentBindingView.md) |  | [optional] 
**Install** | Pointer to **string** |  | [optional] 
**InstallId** | Pointer to **int32** | InstallID is the deploykit_installs row the binding (the keyring reference and the escrow) points at — the value the client mints the bind rental over (target app_install:&lt;install_id&gt;). Present only when the stack exposes bindable variables: nothing to bind, no rental target. | [optional] 
**Stack** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersAppEnvironmentSection

`func NewHandlersAppEnvironmentSection() *HandlersAppEnvironmentSection`

NewHandlersAppEnvironmentSection instantiates a new HandlersAppEnvironmentSection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersAppEnvironmentSectionWithDefaults

`func NewHandlersAppEnvironmentSectionWithDefaults() *HandlersAppEnvironmentSection`

NewHandlersAppEnvironmentSectionWithDefaults instantiates a new HandlersAppEnvironmentSection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBindings

`func (o *HandlersAppEnvironmentSection) GetBindings() []HandlersAppEnvironmentBindingView`

GetBindings returns the Bindings field if non-nil, zero value otherwise.

### GetBindingsOk

`func (o *HandlersAppEnvironmentSection) GetBindingsOk() (*[]HandlersAppEnvironmentBindingView, bool)`

GetBindingsOk returns a tuple with the Bindings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBindings

`func (o *HandlersAppEnvironmentSection) SetBindings(v []HandlersAppEnvironmentBindingView)`

SetBindings sets Bindings field to given value.

### HasBindings

`func (o *HandlersAppEnvironmentSection) HasBindings() bool`

HasBindings returns a boolean if a field has been set.

### GetInstall

`func (o *HandlersAppEnvironmentSection) GetInstall() string`

GetInstall returns the Install field if non-nil, zero value otherwise.

### GetInstallOk

`func (o *HandlersAppEnvironmentSection) GetInstallOk() (*string, bool)`

GetInstallOk returns a tuple with the Install field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstall

`func (o *HandlersAppEnvironmentSection) SetInstall(v string)`

SetInstall sets Install field to given value.

### HasInstall

`func (o *HandlersAppEnvironmentSection) HasInstall() bool`

HasInstall returns a boolean if a field has been set.

### GetInstallId

`func (o *HandlersAppEnvironmentSection) GetInstallId() int32`

GetInstallId returns the InstallId field if non-nil, zero value otherwise.

### GetInstallIdOk

`func (o *HandlersAppEnvironmentSection) GetInstallIdOk() (*int32, bool)`

GetInstallIdOk returns a tuple with the InstallId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallId

`func (o *HandlersAppEnvironmentSection) SetInstallId(v int32)`

SetInstallId sets InstallId field to given value.

### HasInstallId

`func (o *HandlersAppEnvironmentSection) HasInstallId() bool`

HasInstallId returns a boolean if a field has been set.

### GetStack

`func (o *HandlersAppEnvironmentSection) GetStack() string`

GetStack returns the Stack field if non-nil, zero value otherwise.

### GetStackOk

`func (o *HandlersAppEnvironmentSection) GetStackOk() (*string, bool)`

GetStackOk returns a tuple with the Stack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStack

`func (o *HandlersAppEnvironmentSection) SetStack(v string)`

SetStack sets Stack field to given value.

### HasStack

`func (o *HandlersAppEnvironmentSection) HasStack() bool`

HasStack returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


