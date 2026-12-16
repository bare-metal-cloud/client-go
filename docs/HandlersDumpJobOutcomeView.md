# HandlersDumpJobOutcomeView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bytes** | Pointer to **int32** |  | [optional] 
**DestinationRef** | Pointer to **string** |  | [optional] 
**DigestVerified** | Pointer to **bool** |  | [optional] 
**Disclosure** | Pointer to **[]string** |  | [optional] 
**ObjectKey** | Pointer to **string** |  | [optional] 
**Sha256** | Pointer to **string** |  | [optional] 
**Verb** | Pointer to **string** |  | [optional] 
**Verdict** | Pointer to [**HandlersDumpCompletenessVerdictView**](HandlersDumpCompletenessVerdictView.md) |  | [optional] 

## Methods

### NewHandlersDumpJobOutcomeView

`func NewHandlersDumpJobOutcomeView() *HandlersDumpJobOutcomeView`

NewHandlersDumpJobOutcomeView instantiates a new HandlersDumpJobOutcomeView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDumpJobOutcomeViewWithDefaults

`func NewHandlersDumpJobOutcomeViewWithDefaults() *HandlersDumpJobOutcomeView`

NewHandlersDumpJobOutcomeViewWithDefaults instantiates a new HandlersDumpJobOutcomeView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBytes

`func (o *HandlersDumpJobOutcomeView) GetBytes() int32`

GetBytes returns the Bytes field if non-nil, zero value otherwise.

### GetBytesOk

`func (o *HandlersDumpJobOutcomeView) GetBytesOk() (*int32, bool)`

GetBytesOk returns a tuple with the Bytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBytes

`func (o *HandlersDumpJobOutcomeView) SetBytes(v int32)`

SetBytes sets Bytes field to given value.

### HasBytes

`func (o *HandlersDumpJobOutcomeView) HasBytes() bool`

HasBytes returns a boolean if a field has been set.

### GetDestinationRef

`func (o *HandlersDumpJobOutcomeView) GetDestinationRef() string`

GetDestinationRef returns the DestinationRef field if non-nil, zero value otherwise.

### GetDestinationRefOk

`func (o *HandlersDumpJobOutcomeView) GetDestinationRefOk() (*string, bool)`

GetDestinationRefOk returns a tuple with the DestinationRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinationRef

`func (o *HandlersDumpJobOutcomeView) SetDestinationRef(v string)`

SetDestinationRef sets DestinationRef field to given value.

### HasDestinationRef

`func (o *HandlersDumpJobOutcomeView) HasDestinationRef() bool`

HasDestinationRef returns a boolean if a field has been set.

### GetDigestVerified

`func (o *HandlersDumpJobOutcomeView) GetDigestVerified() bool`

GetDigestVerified returns the DigestVerified field if non-nil, zero value otherwise.

### GetDigestVerifiedOk

`func (o *HandlersDumpJobOutcomeView) GetDigestVerifiedOk() (*bool, bool)`

GetDigestVerifiedOk returns a tuple with the DigestVerified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigestVerified

`func (o *HandlersDumpJobOutcomeView) SetDigestVerified(v bool)`

SetDigestVerified sets DigestVerified field to given value.

### HasDigestVerified

`func (o *HandlersDumpJobOutcomeView) HasDigestVerified() bool`

HasDigestVerified returns a boolean if a field has been set.

### GetDisclosure

`func (o *HandlersDumpJobOutcomeView) GetDisclosure() []string`

GetDisclosure returns the Disclosure field if non-nil, zero value otherwise.

### GetDisclosureOk

`func (o *HandlersDumpJobOutcomeView) GetDisclosureOk() (*[]string, bool)`

GetDisclosureOk returns a tuple with the Disclosure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisclosure

`func (o *HandlersDumpJobOutcomeView) SetDisclosure(v []string)`

SetDisclosure sets Disclosure field to given value.

### HasDisclosure

`func (o *HandlersDumpJobOutcomeView) HasDisclosure() bool`

HasDisclosure returns a boolean if a field has been set.

### GetObjectKey

`func (o *HandlersDumpJobOutcomeView) GetObjectKey() string`

GetObjectKey returns the ObjectKey field if non-nil, zero value otherwise.

### GetObjectKeyOk

`func (o *HandlersDumpJobOutcomeView) GetObjectKeyOk() (*string, bool)`

GetObjectKeyOk returns a tuple with the ObjectKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjectKey

`func (o *HandlersDumpJobOutcomeView) SetObjectKey(v string)`

SetObjectKey sets ObjectKey field to given value.

### HasObjectKey

`func (o *HandlersDumpJobOutcomeView) HasObjectKey() bool`

HasObjectKey returns a boolean if a field has been set.

### GetSha256

`func (o *HandlersDumpJobOutcomeView) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *HandlersDumpJobOutcomeView) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *HandlersDumpJobOutcomeView) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.

### HasSha256

`func (o *HandlersDumpJobOutcomeView) HasSha256() bool`

HasSha256 returns a boolean if a field has been set.

### GetVerb

`func (o *HandlersDumpJobOutcomeView) GetVerb() string`

GetVerb returns the Verb field if non-nil, zero value otherwise.

### GetVerbOk

`func (o *HandlersDumpJobOutcomeView) GetVerbOk() (*string, bool)`

GetVerbOk returns a tuple with the Verb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerb

`func (o *HandlersDumpJobOutcomeView) SetVerb(v string)`

SetVerb sets Verb field to given value.

### HasVerb

`func (o *HandlersDumpJobOutcomeView) HasVerb() bool`

HasVerb returns a boolean if a field has been set.

### GetVerdict

`func (o *HandlersDumpJobOutcomeView) GetVerdict() HandlersDumpCompletenessVerdictView`

GetVerdict returns the Verdict field if non-nil, zero value otherwise.

### GetVerdictOk

`func (o *HandlersDumpJobOutcomeView) GetVerdictOk() (*HandlersDumpCompletenessVerdictView, bool)`

GetVerdictOk returns a tuple with the Verdict field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerdict

`func (o *HandlersDumpJobOutcomeView) SetVerdict(v HandlersDumpCompletenessVerdictView)`

SetVerdict sets Verdict field to given value.

### HasVerdict

`func (o *HandlersDumpJobOutcomeView) HasVerdict() bool`

HasVerdict returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


