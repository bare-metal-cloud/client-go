# HandlersAbuseReportListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reports** | Pointer to [**[]ModelsAppAbuseReport**](ModelsAppAbuseReport.md) |  | [optional] 
**Summary** | Pointer to [**HandlersAbuseReportSummary**](HandlersAbuseReportSummary.md) |  | [optional] 
**Total** | Pointer to **int32** |  | [optional] 

## Methods

### NewHandlersAbuseReportListResponse

`func NewHandlersAbuseReportListResponse() *HandlersAbuseReportListResponse`

NewHandlersAbuseReportListResponse instantiates a new HandlersAbuseReportListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersAbuseReportListResponseWithDefaults

`func NewHandlersAbuseReportListResponseWithDefaults() *HandlersAbuseReportListResponse`

NewHandlersAbuseReportListResponseWithDefaults instantiates a new HandlersAbuseReportListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReports

`func (o *HandlersAbuseReportListResponse) GetReports() []ModelsAppAbuseReport`

GetReports returns the Reports field if non-nil, zero value otherwise.

### GetReportsOk

`func (o *HandlersAbuseReportListResponse) GetReportsOk() (*[]ModelsAppAbuseReport, bool)`

GetReportsOk returns a tuple with the Reports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReports

`func (o *HandlersAbuseReportListResponse) SetReports(v []ModelsAppAbuseReport)`

SetReports sets Reports field to given value.

### HasReports

`func (o *HandlersAbuseReportListResponse) HasReports() bool`

HasReports returns a boolean if a field has been set.

### GetSummary

`func (o *HandlersAbuseReportListResponse) GetSummary() HandlersAbuseReportSummary`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *HandlersAbuseReportListResponse) GetSummaryOk() (*HandlersAbuseReportSummary, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *HandlersAbuseReportListResponse) SetSummary(v HandlersAbuseReportSummary)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *HandlersAbuseReportListResponse) HasSummary() bool`

HasSummary returns a boolean if a field has been set.

### GetTotal

`func (o *HandlersAbuseReportListResponse) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *HandlersAbuseReportListResponse) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *HandlersAbuseReportListResponse) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *HandlersAbuseReportListResponse) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


