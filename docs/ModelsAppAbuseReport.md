# ModelsAppAbuseReport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | Pointer to **string** | Address is the reported app host under the platform apps domain, normalized to lowercase. | [optional] 
**Category** | Pointer to **string** | Category is the report category (e.g. phishing, malware). | [optional] 
**CreatedAt** | Pointer to **string** | CreatedAt is the report stamp (the queue reads newest first). | [optional] 
**DecisionReason** | Pointer to **string** | DecisionReason is the staff decision note (set when the report is dismissed or actioned). | [optional] 
**Details** | Pointer to **string** | Details is the reporter&#39;s free-text account (length-capped at the handler). | [optional] 
**EvidenceCheckedAt** | Pointer to **string** | EvidenceCheckedAt is stamped when a staff evidence check moves the report open -&gt; reviewing (nil while unchecked). | [optional] 
**EvidenceUrl** | Pointer to **string** | EvidenceURL is the optional reporter-supplied evidence link. | [optional] 
**Id** | Pointer to **int32** |  | [optional] 
**OrgId** | Pointer to **int32** | OrgID is the owning org of the reported application (best-effort lookup from the address; nil when no live app maps to it — the reporter may report an address that no longer resolves). | [optional] 
**ReporterEmail** | Pointer to **string** | ReporterEmail is the optional reporter contact — STAFF-ONLY: the public surface never echoes it. | [optional] 
**Source** | Pointer to **string** | Source is where the report arrived (see the source vocabulary). | [optional] 
**StaffUserId** | Pointer to **int32** | StaffUserID is the staff user who last decided the report (nil while open/reviewing). | [optional] 
**Status** | Pointer to **string** | Status is the queue state (see the status vocabulary). | [optional] 
**Ticket** | Pointer to **string** | Ticket is the optional tracking reference recorded with the staff evidence check (BAR-8409 staff writes). | [optional] 
**UpdatedAt** | Pointer to **string** |  | [optional] 

## Methods

### NewModelsAppAbuseReport

`func NewModelsAppAbuseReport() *ModelsAppAbuseReport`

NewModelsAppAbuseReport instantiates a new ModelsAppAbuseReport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModelsAppAbuseReportWithDefaults

`func NewModelsAppAbuseReportWithDefaults() *ModelsAppAbuseReport`

NewModelsAppAbuseReportWithDefaults instantiates a new ModelsAppAbuseReport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *ModelsAppAbuseReport) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *ModelsAppAbuseReport) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *ModelsAppAbuseReport) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *ModelsAppAbuseReport) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetCategory

`func (o *ModelsAppAbuseReport) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *ModelsAppAbuseReport) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *ModelsAppAbuseReport) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *ModelsAppAbuseReport) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetCreatedAt

`func (o *ModelsAppAbuseReport) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ModelsAppAbuseReport) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ModelsAppAbuseReport) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *ModelsAppAbuseReport) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDecisionReason

`func (o *ModelsAppAbuseReport) GetDecisionReason() string`

GetDecisionReason returns the DecisionReason field if non-nil, zero value otherwise.

### GetDecisionReasonOk

`func (o *ModelsAppAbuseReport) GetDecisionReasonOk() (*string, bool)`

GetDecisionReasonOk returns a tuple with the DecisionReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecisionReason

`func (o *ModelsAppAbuseReport) SetDecisionReason(v string)`

SetDecisionReason sets DecisionReason field to given value.

### HasDecisionReason

`func (o *ModelsAppAbuseReport) HasDecisionReason() bool`

HasDecisionReason returns a boolean if a field has been set.

### GetDetails

`func (o *ModelsAppAbuseReport) GetDetails() string`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *ModelsAppAbuseReport) GetDetailsOk() (*string, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *ModelsAppAbuseReport) SetDetails(v string)`

SetDetails sets Details field to given value.

### HasDetails

`func (o *ModelsAppAbuseReport) HasDetails() bool`

HasDetails returns a boolean if a field has been set.

### GetEvidenceCheckedAt

`func (o *ModelsAppAbuseReport) GetEvidenceCheckedAt() string`

GetEvidenceCheckedAt returns the EvidenceCheckedAt field if non-nil, zero value otherwise.

### GetEvidenceCheckedAtOk

`func (o *ModelsAppAbuseReport) GetEvidenceCheckedAtOk() (*string, bool)`

GetEvidenceCheckedAtOk returns a tuple with the EvidenceCheckedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvidenceCheckedAt

`func (o *ModelsAppAbuseReport) SetEvidenceCheckedAt(v string)`

SetEvidenceCheckedAt sets EvidenceCheckedAt field to given value.

### HasEvidenceCheckedAt

`func (o *ModelsAppAbuseReport) HasEvidenceCheckedAt() bool`

HasEvidenceCheckedAt returns a boolean if a field has been set.

### GetEvidenceUrl

`func (o *ModelsAppAbuseReport) GetEvidenceUrl() string`

GetEvidenceUrl returns the EvidenceUrl field if non-nil, zero value otherwise.

### GetEvidenceUrlOk

`func (o *ModelsAppAbuseReport) GetEvidenceUrlOk() (*string, bool)`

GetEvidenceUrlOk returns a tuple with the EvidenceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvidenceUrl

`func (o *ModelsAppAbuseReport) SetEvidenceUrl(v string)`

SetEvidenceUrl sets EvidenceUrl field to given value.

### HasEvidenceUrl

`func (o *ModelsAppAbuseReport) HasEvidenceUrl() bool`

HasEvidenceUrl returns a boolean if a field has been set.

### GetId

`func (o *ModelsAppAbuseReport) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ModelsAppAbuseReport) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ModelsAppAbuseReport) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *ModelsAppAbuseReport) HasId() bool`

HasId returns a boolean if a field has been set.

### GetOrgId

`func (o *ModelsAppAbuseReport) GetOrgId() int32`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *ModelsAppAbuseReport) GetOrgIdOk() (*int32, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *ModelsAppAbuseReport) SetOrgId(v int32)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *ModelsAppAbuseReport) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetReporterEmail

`func (o *ModelsAppAbuseReport) GetReporterEmail() string`

GetReporterEmail returns the ReporterEmail field if non-nil, zero value otherwise.

### GetReporterEmailOk

`func (o *ModelsAppAbuseReport) GetReporterEmailOk() (*string, bool)`

GetReporterEmailOk returns a tuple with the ReporterEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReporterEmail

`func (o *ModelsAppAbuseReport) SetReporterEmail(v string)`

SetReporterEmail sets ReporterEmail field to given value.

### HasReporterEmail

`func (o *ModelsAppAbuseReport) HasReporterEmail() bool`

HasReporterEmail returns a boolean if a field has been set.

### GetSource

`func (o *ModelsAppAbuseReport) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *ModelsAppAbuseReport) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *ModelsAppAbuseReport) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *ModelsAppAbuseReport) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetStaffUserId

`func (o *ModelsAppAbuseReport) GetStaffUserId() int32`

GetStaffUserId returns the StaffUserId field if non-nil, zero value otherwise.

### GetStaffUserIdOk

`func (o *ModelsAppAbuseReport) GetStaffUserIdOk() (*int32, bool)`

GetStaffUserIdOk returns a tuple with the StaffUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStaffUserId

`func (o *ModelsAppAbuseReport) SetStaffUserId(v int32)`

SetStaffUserId sets StaffUserId field to given value.

### HasStaffUserId

`func (o *ModelsAppAbuseReport) HasStaffUserId() bool`

HasStaffUserId returns a boolean if a field has been set.

### GetStatus

`func (o *ModelsAppAbuseReport) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ModelsAppAbuseReport) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ModelsAppAbuseReport) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ModelsAppAbuseReport) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTicket

`func (o *ModelsAppAbuseReport) GetTicket() string`

GetTicket returns the Ticket field if non-nil, zero value otherwise.

### GetTicketOk

`func (o *ModelsAppAbuseReport) GetTicketOk() (*string, bool)`

GetTicketOk returns a tuple with the Ticket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTicket

`func (o *ModelsAppAbuseReport) SetTicket(v string)`

SetTicket sets Ticket field to given value.

### HasTicket

`func (o *ModelsAppAbuseReport) HasTicket() bool`

HasTicket returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ModelsAppAbuseReport) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ModelsAppAbuseReport) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ModelsAppAbuseReport) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ModelsAppAbuseReport) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


