# BuilderCanaryParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DwellMinutes** | Pointer to **int32** | each step&#39;s dwell before the gates decide, minutes ≥ 1 | [optional] 
**InitialWeight** | Pointer to **int32** | the first traffic slice, whole percent 1–99 | [optional] 
**Promote** | Pointer to **string** | auto | manual | [optional] 
**StepWeight** | Pointer to **int32** | the percent added per step, whole percent 1–99 | [optional] 

## Methods

### NewBuilderCanaryParams

`func NewBuilderCanaryParams() *BuilderCanaryParams`

NewBuilderCanaryParams instantiates a new BuilderCanaryParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBuilderCanaryParamsWithDefaults

`func NewBuilderCanaryParamsWithDefaults() *BuilderCanaryParams`

NewBuilderCanaryParamsWithDefaults instantiates a new BuilderCanaryParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDwellMinutes

`func (o *BuilderCanaryParams) GetDwellMinutes() int32`

GetDwellMinutes returns the DwellMinutes field if non-nil, zero value otherwise.

### GetDwellMinutesOk

`func (o *BuilderCanaryParams) GetDwellMinutesOk() (*int32, bool)`

GetDwellMinutesOk returns a tuple with the DwellMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDwellMinutes

`func (o *BuilderCanaryParams) SetDwellMinutes(v int32)`

SetDwellMinutes sets DwellMinutes field to given value.

### HasDwellMinutes

`func (o *BuilderCanaryParams) HasDwellMinutes() bool`

HasDwellMinutes returns a boolean if a field has been set.

### GetInitialWeight

`func (o *BuilderCanaryParams) GetInitialWeight() int32`

GetInitialWeight returns the InitialWeight field if non-nil, zero value otherwise.

### GetInitialWeightOk

`func (o *BuilderCanaryParams) GetInitialWeightOk() (*int32, bool)`

GetInitialWeightOk returns a tuple with the InitialWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInitialWeight

`func (o *BuilderCanaryParams) SetInitialWeight(v int32)`

SetInitialWeight sets InitialWeight field to given value.

### HasInitialWeight

`func (o *BuilderCanaryParams) HasInitialWeight() bool`

HasInitialWeight returns a boolean if a field has been set.

### GetPromote

`func (o *BuilderCanaryParams) GetPromote() string`

GetPromote returns the Promote field if non-nil, zero value otherwise.

### GetPromoteOk

`func (o *BuilderCanaryParams) GetPromoteOk() (*string, bool)`

GetPromoteOk returns a tuple with the Promote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPromote

`func (o *BuilderCanaryParams) SetPromote(v string)`

SetPromote sets Promote field to given value.

### HasPromote

`func (o *BuilderCanaryParams) HasPromote() bool`

HasPromote returns a boolean if a field has been set.

### GetStepWeight

`func (o *BuilderCanaryParams) GetStepWeight() int32`

GetStepWeight returns the StepWeight field if non-nil, zero value otherwise.

### GetStepWeightOk

`func (o *BuilderCanaryParams) GetStepWeightOk() (*int32, bool)`

GetStepWeightOk returns a tuple with the StepWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepWeight

`func (o *BuilderCanaryParams) SetStepWeight(v int32)`

SetStepWeight sets StepWeight field to given value.

### HasStepWeight

`func (o *BuilderCanaryParams) HasStepWeight() bool`

HasStepWeight returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


