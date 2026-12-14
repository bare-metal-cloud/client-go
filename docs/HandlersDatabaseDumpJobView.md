# HandlersDatabaseDumpJobView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **string** |  | [optional] 
**CurrentStep** | Pointer to **string** |  | [optional] 
**ErrorMessage** | Pointer to **string** |  | [optional] 
**FailureCode** | Pointer to **string** |  | [optional] 
**JobId** | Pointer to **string** |  | [optional] 
**JobType** | Pointer to **string** |  | [optional] 
**Outcome** | Pointer to [**HandlersDumpJobOutcomeView**](HandlersDumpJobOutcomeView.md) |  | [optional] 
**Progress** | Pointer to **int32** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewHandlersDatabaseDumpJobView

`func NewHandlersDatabaseDumpJobView() *HandlersDatabaseDumpJobView`

NewHandlersDatabaseDumpJobView instantiates a new HandlersDatabaseDumpJobView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseDumpJobViewWithDefaults

`func NewHandlersDatabaseDumpJobViewWithDefaults() *HandlersDatabaseDumpJobView`

NewHandlersDatabaseDumpJobViewWithDefaults instantiates a new HandlersDatabaseDumpJobView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *HandlersDatabaseDumpJobView) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HandlersDatabaseDumpJobView) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HandlersDatabaseDumpJobView) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *HandlersDatabaseDumpJobView) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCurrentStep

`func (o *HandlersDatabaseDumpJobView) GetCurrentStep() string`

GetCurrentStep returns the CurrentStep field if non-nil, zero value otherwise.

### GetCurrentStepOk

`func (o *HandlersDatabaseDumpJobView) GetCurrentStepOk() (*string, bool)`

GetCurrentStepOk returns a tuple with the CurrentStep field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentStep

`func (o *HandlersDatabaseDumpJobView) SetCurrentStep(v string)`

SetCurrentStep sets CurrentStep field to given value.

### HasCurrentStep

`func (o *HandlersDatabaseDumpJobView) HasCurrentStep() bool`

HasCurrentStep returns a boolean if a field has been set.

### GetErrorMessage

`func (o *HandlersDatabaseDumpJobView) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *HandlersDatabaseDumpJobView) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *HandlersDatabaseDumpJobView) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *HandlersDatabaseDumpJobView) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### GetFailureCode

`func (o *HandlersDatabaseDumpJobView) GetFailureCode() string`

GetFailureCode returns the FailureCode field if non-nil, zero value otherwise.

### GetFailureCodeOk

`func (o *HandlersDatabaseDumpJobView) GetFailureCodeOk() (*string, bool)`

GetFailureCodeOk returns a tuple with the FailureCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailureCode

`func (o *HandlersDatabaseDumpJobView) SetFailureCode(v string)`

SetFailureCode sets FailureCode field to given value.

### HasFailureCode

`func (o *HandlersDatabaseDumpJobView) HasFailureCode() bool`

HasFailureCode returns a boolean if a field has been set.

### GetJobId

`func (o *HandlersDatabaseDumpJobView) GetJobId() string`

GetJobId returns the JobId field if non-nil, zero value otherwise.

### GetJobIdOk

`func (o *HandlersDatabaseDumpJobView) GetJobIdOk() (*string, bool)`

GetJobIdOk returns a tuple with the JobId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobId

`func (o *HandlersDatabaseDumpJobView) SetJobId(v string)`

SetJobId sets JobId field to given value.

### HasJobId

`func (o *HandlersDatabaseDumpJobView) HasJobId() bool`

HasJobId returns a boolean if a field has been set.

### GetJobType

`func (o *HandlersDatabaseDumpJobView) GetJobType() string`

GetJobType returns the JobType field if non-nil, zero value otherwise.

### GetJobTypeOk

`func (o *HandlersDatabaseDumpJobView) GetJobTypeOk() (*string, bool)`

GetJobTypeOk returns a tuple with the JobType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobType

`func (o *HandlersDatabaseDumpJobView) SetJobType(v string)`

SetJobType sets JobType field to given value.

### HasJobType

`func (o *HandlersDatabaseDumpJobView) HasJobType() bool`

HasJobType returns a boolean if a field has been set.

### GetOutcome

`func (o *HandlersDatabaseDumpJobView) GetOutcome() HandlersDumpJobOutcomeView`

GetOutcome returns the Outcome field if non-nil, zero value otherwise.

### GetOutcomeOk

`func (o *HandlersDatabaseDumpJobView) GetOutcomeOk() (*HandlersDumpJobOutcomeView, bool)`

GetOutcomeOk returns a tuple with the Outcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcome

`func (o *HandlersDatabaseDumpJobView) SetOutcome(v HandlersDumpJobOutcomeView)`

SetOutcome sets Outcome field to given value.

### HasOutcome

`func (o *HandlersDatabaseDumpJobView) HasOutcome() bool`

HasOutcome returns a boolean if a field has been set.

### GetProgress

`func (o *HandlersDatabaseDumpJobView) GetProgress() int32`

GetProgress returns the Progress field if non-nil, zero value otherwise.

### GetProgressOk

`func (o *HandlersDatabaseDumpJobView) GetProgressOk() (*int32, bool)`

GetProgressOk returns a tuple with the Progress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgress

`func (o *HandlersDatabaseDumpJobView) SetProgress(v int32)`

SetProgress sets Progress field to given value.

### HasProgress

`func (o *HandlersDatabaseDumpJobView) HasProgress() bool`

HasProgress returns a boolean if a field has been set.

### GetStatus

`func (o *HandlersDatabaseDumpJobView) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *HandlersDatabaseDumpJobView) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *HandlersDatabaseDumpJobView) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *HandlersDatabaseDumpJobView) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *HandlersDatabaseDumpJobView) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *HandlersDatabaseDumpJobView) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *HandlersDatabaseDumpJobView) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *HandlersDatabaseDumpJobView) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


