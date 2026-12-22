# HandlersAgentReenrollCommandResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Command** | Pointer to **string** |  | [optional] 
**GuardEnrollment** | Pointer to **string** | GuardEnrollment (BAR-12927): \&quot;enrolled\&quot; when the command above carries the guard env on its sudo segment (the caller passed guardPubkey / guardRoster), \&quot;absent\&quot; when it does not — the same field and wording the install-command routes answer (BAR-12758). | [optional] 

## Methods

### NewHandlersAgentReenrollCommandResponse

`func NewHandlersAgentReenrollCommandResponse() *HandlersAgentReenrollCommandResponse`

NewHandlersAgentReenrollCommandResponse instantiates a new HandlersAgentReenrollCommandResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersAgentReenrollCommandResponseWithDefaults

`func NewHandlersAgentReenrollCommandResponseWithDefaults() *HandlersAgentReenrollCommandResponse`

NewHandlersAgentReenrollCommandResponseWithDefaults instantiates a new HandlersAgentReenrollCommandResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommand

`func (o *HandlersAgentReenrollCommandResponse) GetCommand() string`

GetCommand returns the Command field if non-nil, zero value otherwise.

### GetCommandOk

`func (o *HandlersAgentReenrollCommandResponse) GetCommandOk() (*string, bool)`

GetCommandOk returns a tuple with the Command field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommand

`func (o *HandlersAgentReenrollCommandResponse) SetCommand(v string)`

SetCommand sets Command field to given value.

### HasCommand

`func (o *HandlersAgentReenrollCommandResponse) HasCommand() bool`

HasCommand returns a boolean if a field has been set.

### GetGuardEnrollment

`func (o *HandlersAgentReenrollCommandResponse) GetGuardEnrollment() string`

GetGuardEnrollment returns the GuardEnrollment field if non-nil, zero value otherwise.

### GetGuardEnrollmentOk

`func (o *HandlersAgentReenrollCommandResponse) GetGuardEnrollmentOk() (*string, bool)`

GetGuardEnrollmentOk returns a tuple with the GuardEnrollment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuardEnrollment

`func (o *HandlersAgentReenrollCommandResponse) SetGuardEnrollment(v string)`

SetGuardEnrollment sets GuardEnrollment field to given value.

### HasGuardEnrollment

`func (o *HandlersAgentReenrollCommandResponse) HasGuardEnrollment() bool`

HasGuardEnrollment returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


