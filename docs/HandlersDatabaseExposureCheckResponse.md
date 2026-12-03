# HandlersDatabaseExposureCheckResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckedAt** | Pointer to **string** |  | [optional] 
**Engine** | Pointer to **string** |  | [optional] 
**Host** | Pointer to **string** |  | [optional] 
**Line** | Pointer to **string** |  | [optional] 
**Port** | Pointer to **int32** |  | [optional] 
**Reason** | Pointer to **string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**Tls** | Pointer to **string** |  | [optional] 
**TlsServed** | Pointer to **bool** |  | [optional] 

## Methods

### NewHandlersDatabaseExposureCheckResponse

`func NewHandlersDatabaseExposureCheckResponse() *HandlersDatabaseExposureCheckResponse`

NewHandlersDatabaseExposureCheckResponse instantiates a new HandlersDatabaseExposureCheckResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseExposureCheckResponseWithDefaults

`func NewHandlersDatabaseExposureCheckResponseWithDefaults() *HandlersDatabaseExposureCheckResponse`

NewHandlersDatabaseExposureCheckResponseWithDefaults instantiates a new HandlersDatabaseExposureCheckResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckedAt

`func (o *HandlersDatabaseExposureCheckResponse) GetCheckedAt() string`

GetCheckedAt returns the CheckedAt field if non-nil, zero value otherwise.

### GetCheckedAtOk

`func (o *HandlersDatabaseExposureCheckResponse) GetCheckedAtOk() (*string, bool)`

GetCheckedAtOk returns a tuple with the CheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckedAt

`func (o *HandlersDatabaseExposureCheckResponse) SetCheckedAt(v string)`

SetCheckedAt sets CheckedAt field to given value.

### HasCheckedAt

`func (o *HandlersDatabaseExposureCheckResponse) HasCheckedAt() bool`

HasCheckedAt returns a boolean if a field has been set.

### GetEngine

`func (o *HandlersDatabaseExposureCheckResponse) GetEngine() string`

GetEngine returns the Engine field if non-nil, zero value otherwise.

### GetEngineOk

`func (o *HandlersDatabaseExposureCheckResponse) GetEngineOk() (*string, bool)`

GetEngineOk returns a tuple with the Engine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEngine

`func (o *HandlersDatabaseExposureCheckResponse) SetEngine(v string)`

SetEngine sets Engine field to given value.

### HasEngine

`func (o *HandlersDatabaseExposureCheckResponse) HasEngine() bool`

HasEngine returns a boolean if a field has been set.

### GetHost

`func (o *HandlersDatabaseExposureCheckResponse) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *HandlersDatabaseExposureCheckResponse) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *HandlersDatabaseExposureCheckResponse) SetHost(v string)`

SetHost sets Host field to given value.

### HasHost

`func (o *HandlersDatabaseExposureCheckResponse) HasHost() bool`

HasHost returns a boolean if a field has been set.

### GetLine

`func (o *HandlersDatabaseExposureCheckResponse) GetLine() string`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *HandlersDatabaseExposureCheckResponse) GetLineOk() (*string, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *HandlersDatabaseExposureCheckResponse) SetLine(v string)`

SetLine sets Line field to given value.

### HasLine

`func (o *HandlersDatabaseExposureCheckResponse) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetPort

`func (o *HandlersDatabaseExposureCheckResponse) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *HandlersDatabaseExposureCheckResponse) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *HandlersDatabaseExposureCheckResponse) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *HandlersDatabaseExposureCheckResponse) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetReason

`func (o *HandlersDatabaseExposureCheckResponse) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *HandlersDatabaseExposureCheckResponse) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *HandlersDatabaseExposureCheckResponse) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *HandlersDatabaseExposureCheckResponse) HasReason() bool`

HasReason returns a boolean if a field has been set.

### GetStatus

`func (o *HandlersDatabaseExposureCheckResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HandlersDatabaseExposureCheckResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HandlersDatabaseExposureCheckResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *HandlersDatabaseExposureCheckResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTls

`func (o *HandlersDatabaseExposureCheckResponse) GetTls() string`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *HandlersDatabaseExposureCheckResponse) GetTlsOk() (*string, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *HandlersDatabaseExposureCheckResponse) SetTls(v string)`

SetTls sets Tls field to given value.

### HasTls

`func (o *HandlersDatabaseExposureCheckResponse) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetTlsServed

`func (o *HandlersDatabaseExposureCheckResponse) GetTlsServed() bool`

GetTlsServed returns the TlsServed field if non-nil, zero value otherwise.

### GetTlsServedOk

`func (o *HandlersDatabaseExposureCheckResponse) GetTlsServedOk() (*bool, bool)`

GetTlsServedOk returns a tuple with the TlsServed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTlsServed

`func (o *HandlersDatabaseExposureCheckResponse) SetTlsServed(v bool)`

SetTlsServed sets TlsServed field to given value.

### HasTlsServed

`func (o *HandlersDatabaseExposureCheckResponse) HasTlsServed() bool`

HasTlsServed returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


