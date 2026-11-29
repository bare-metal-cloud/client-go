# BuilderDeployStrategy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Canary** | Pointer to [**BuilderCanaryParams**](BuilderCanaryParams.md) |  | [optional] 
**Kind** | Pointer to **string** |  | [optional] 

## Methods

### NewBuilderDeployStrategy

`func NewBuilderDeployStrategy() *BuilderDeployStrategy`

NewBuilderDeployStrategy instantiates a new BuilderDeployStrategy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBuilderDeployStrategyWithDefaults

`func NewBuilderDeployStrategyWithDefaults() *BuilderDeployStrategy`

NewBuilderDeployStrategyWithDefaults instantiates a new BuilderDeployStrategy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCanary

`func (o *BuilderDeployStrategy) GetCanary() BuilderCanaryParams`

GetCanary returns the Canary field if non-nil, zero value otherwise.

### GetCanaryOk

`func (o *BuilderDeployStrategy) GetCanaryOk() (*BuilderCanaryParams, bool)`

GetCanaryOk returns a tuple with the Canary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCanary

`func (o *BuilderDeployStrategy) SetCanary(v BuilderCanaryParams)`

SetCanary sets Canary field to given value.

### HasCanary

`func (o *BuilderDeployStrategy) HasCanary() bool`

HasCanary returns a boolean if a field has been set.

### GetKind

`func (o *BuilderDeployStrategy) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *BuilderDeployStrategy) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *BuilderDeployStrategy) SetKind(v string)`

SetKind sets Kind field to given value.

### HasKind

`func (o *BuilderDeployStrategy) HasKind() bool`

HasKind returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


