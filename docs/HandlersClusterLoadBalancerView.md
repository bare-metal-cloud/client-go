# HandlersClusterLoadBalancerView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | Pointer to **string** |  | [optional] 
**ClientIpConvention** | Pointer to **string** |  | [optional] 
**ClusterId** | Pointer to **int32** |  | [optional] 
**Declared** | Pointer to **bool** |  | [optional] 
**LastCheckAt** | Pointer to **string** |  | [optional] 
**LastErrorCode** | Pointer to **string** |  | [optional] 
**TlsMode** | Pointer to **string** |  | [optional] 
**Verified** | Pointer to **bool** |  | [optional] 
**VerifiedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersClusterLoadBalancerView

`func NewHandlersClusterLoadBalancerView() *HandlersClusterLoadBalancerView`

NewHandlersClusterLoadBalancerView instantiates a new HandlersClusterLoadBalancerView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersClusterLoadBalancerViewWithDefaults

`func NewHandlersClusterLoadBalancerViewWithDefaults() *HandlersClusterLoadBalancerView`

NewHandlersClusterLoadBalancerViewWithDefaults instantiates a new HandlersClusterLoadBalancerView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *HandlersClusterLoadBalancerView) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *HandlersClusterLoadBalancerView) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *HandlersClusterLoadBalancerView) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *HandlersClusterLoadBalancerView) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetClientIpConvention

`func (o *HandlersClusterLoadBalancerView) GetClientIpConvention() string`

GetClientIpConvention returns the ClientIpConvention field if non-nil, zero value otherwise.

### GetClientIpConventionOk

`func (o *HandlersClusterLoadBalancerView) GetClientIpConventionOk() (*string, bool)`

GetClientIpConventionOk returns a tuple with the ClientIpConvention field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIpConvention

`func (o *HandlersClusterLoadBalancerView) SetClientIpConvention(v string)`

SetClientIpConvention sets ClientIpConvention field to given value.

### HasClientIpConvention

`func (o *HandlersClusterLoadBalancerView) HasClientIpConvention() bool`

HasClientIpConvention returns a boolean if a field has been set.

### GetClusterId

`func (o *HandlersClusterLoadBalancerView) GetClusterId() int32`

GetClusterId returns the ClusterId field if non-nil, zero value otherwise.

### GetClusterIdOk

`func (o *HandlersClusterLoadBalancerView) GetClusterIdOk() (*int32, bool)`

GetClusterIdOk returns a tuple with the ClusterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterId

`func (o *HandlersClusterLoadBalancerView) SetClusterId(v int32)`

SetClusterId sets ClusterId field to given value.

### HasClusterId

`func (o *HandlersClusterLoadBalancerView) HasClusterId() bool`

HasClusterId returns a boolean if a field has been set.

### GetDeclared

`func (o *HandlersClusterLoadBalancerView) GetDeclared() bool`

GetDeclared returns the Declared field if non-nil, zero value otherwise.

### GetDeclaredOk

`func (o *HandlersClusterLoadBalancerView) GetDeclaredOk() (*bool, bool)`

GetDeclaredOk returns a tuple with the Declared field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeclared

`func (o *HandlersClusterLoadBalancerView) SetDeclared(v bool)`

SetDeclared sets Declared field to given value.

### HasDeclared

`func (o *HandlersClusterLoadBalancerView) HasDeclared() bool`

HasDeclared returns a boolean if a field has been set.

### GetLastCheckAt

`func (o *HandlersClusterLoadBalancerView) GetLastCheckAt() string`

GetLastCheckAt returns the LastCheckAt field if non-nil, zero value otherwise.

### GetLastCheckAtOk

`func (o *HandlersClusterLoadBalancerView) GetLastCheckAtOk() (*string, bool)`

GetLastCheckAtOk returns a tuple with the LastCheckAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastCheckAt

`func (o *HandlersClusterLoadBalancerView) SetLastCheckAt(v string)`

SetLastCheckAt sets LastCheckAt field to given value.

### HasLastCheckAt

`func (o *HandlersClusterLoadBalancerView) HasLastCheckAt() bool`

HasLastCheckAt returns a boolean if a field has been set.

### GetLastErrorCode

`func (o *HandlersClusterLoadBalancerView) GetLastErrorCode() string`

GetLastErrorCode returns the LastErrorCode field if non-nil, zero value otherwise.

### GetLastErrorCodeOk

`func (o *HandlersClusterLoadBalancerView) GetLastErrorCodeOk() (*string, bool)`

GetLastErrorCodeOk returns a tuple with the LastErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastErrorCode

`func (o *HandlersClusterLoadBalancerView) SetLastErrorCode(v string)`

SetLastErrorCode sets LastErrorCode field to given value.

### HasLastErrorCode

`func (o *HandlersClusterLoadBalancerView) HasLastErrorCode() bool`

HasLastErrorCode returns a boolean if a field has been set.

### GetTlsMode

`func (o *HandlersClusterLoadBalancerView) GetTlsMode() string`

GetTlsMode returns the TlsMode field if non-nil, zero value otherwise.

### GetTlsModeOk

`func (o *HandlersClusterLoadBalancerView) GetTlsModeOk() (*string, bool)`

GetTlsModeOk returns a tuple with the TlsMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTlsMode

`func (o *HandlersClusterLoadBalancerView) SetTlsMode(v string)`

SetTlsMode sets TlsMode field to given value.

### HasTlsMode

`func (o *HandlersClusterLoadBalancerView) HasTlsMode() bool`

HasTlsMode returns a boolean if a field has been set.

### GetVerified

`func (o *HandlersClusterLoadBalancerView) GetVerified() bool`

GetVerified returns the Verified field if non-nil, zero value otherwise.

### GetVerifiedOk

`func (o *HandlersClusterLoadBalancerView) GetVerifiedOk() (*bool, bool)`

GetVerifiedOk returns a tuple with the Verified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerified

`func (o *HandlersClusterLoadBalancerView) SetVerified(v bool)`

SetVerified sets Verified field to given value.

### HasVerified

`func (o *HandlersClusterLoadBalancerView) HasVerified() bool`

HasVerified returns a boolean if a field has been set.

### GetVerifiedAt

`func (o *HandlersClusterLoadBalancerView) GetVerifiedAt() string`

GetVerifiedAt returns the VerifiedAt field if non-nil, zero value otherwise.

### GetVerifiedAtOk

`func (o *HandlersClusterLoadBalancerView) GetVerifiedAtOk() (*string, bool)`

GetVerifiedAtOk returns a tuple with the VerifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedAt

`func (o *HandlersClusterLoadBalancerView) SetVerifiedAt(v string)`

SetVerifiedAt sets VerifiedAt field to given value.

### HasVerifiedAt

`func (o *HandlersClusterLoadBalancerView) HasVerifiedAt() bool`

HasVerifiedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


