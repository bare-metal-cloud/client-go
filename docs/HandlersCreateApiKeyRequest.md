# HandlersCreateApiKeyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientEnvelope** | Pointer to [**HandlersClientEnvelopeDTO**](HandlersClientEnvelopeDTO.md) |  | [optional] 
**Scope** | Pointer to **string** |  | [optional] 
**Title** | **string** |  | 
**Value** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersCreateApiKeyRequest

`func NewHandlersCreateApiKeyRequest(title string, ) *HandlersCreateApiKeyRequest`

NewHandlersCreateApiKeyRequest instantiates a new HandlersCreateApiKeyRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersCreateApiKeyRequestWithDefaults

`func NewHandlersCreateApiKeyRequestWithDefaults() *HandlersCreateApiKeyRequest`

NewHandlersCreateApiKeyRequestWithDefaults instantiates a new HandlersCreateApiKeyRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientEnvelope

`func (o *HandlersCreateApiKeyRequest) GetClientEnvelope() HandlersClientEnvelopeDTO`

GetClientEnvelope returns the ClientEnvelope field if non-nil, zero value otherwise.

### GetClientEnvelopeOk

`func (o *HandlersCreateApiKeyRequest) GetClientEnvelopeOk() (*HandlersClientEnvelopeDTO, bool)`

GetClientEnvelopeOk returns a tuple with the ClientEnvelope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientEnvelope

`func (o *HandlersCreateApiKeyRequest) SetClientEnvelope(v HandlersClientEnvelopeDTO)`

SetClientEnvelope sets ClientEnvelope field to given value.

### HasClientEnvelope

`func (o *HandlersCreateApiKeyRequest) HasClientEnvelope() bool`

HasClientEnvelope returns a boolean if a field has been set.

### GetScope

`func (o *HandlersCreateApiKeyRequest) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *HandlersCreateApiKeyRequest) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *HandlersCreateApiKeyRequest) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *HandlersCreateApiKeyRequest) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetTitle

`func (o *HandlersCreateApiKeyRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *HandlersCreateApiKeyRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *HandlersCreateApiKeyRequest) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetValue

`func (o *HandlersCreateApiKeyRequest) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *HandlersCreateApiKeyRequest) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *HandlersCreateApiKeyRequest) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *HandlersCreateApiKeyRequest) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


