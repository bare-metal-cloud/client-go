# HandlersDatabaseBackupView

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DestinationRef** | Pointer to **string** | DestinationRef/ObjectKey/Digest are the archive handle — the same facts the restore door takes, so restore-by-name rides this list. | [optional] 
**Digest** | Pointer to **string** |  | [optional] 
**Kind** | Pointer to **string** | Kind is the backup kind in the customer&#39;s vocabulary: scheduled, pre-upgrade, post-upgrade, on-demand. The ledger stores the engine&#39;s reason tag; \&quot;manual\&quot; renders as on-demand. | [optional] 
**ObjectKey** | Pointer to **string** |  | [optional] 
**Restorable** | Pointer to **bool** | Restorable is the ledger&#39;s PRESENCE law (review r1 nit): the purge deletes the ledger row when the archive leaves storage, so an entry PRESENT here means the archive exists at the install&#39;s configured destination and is restorable by the restore door — restorable tracks presence, not an independent probe. | [optional] 
**SizeBytes** | Pointer to **int64** | SizeBytes carries format:\&quot;int64\&quot;: without it the spec says bare \&quot;integer\&quot; and the generated SDK model decodes it into an int32 — any archive over 2 GiB breaks the whole list call (BAR-12266). | [optional] 
**TakenAt** | Pointer to **string** | TakenAt is the backup&#39;s park stamp (its created-at). | [optional] 
**VerifiedAt** | Pointer to **string** | VerifiedAt is when a restore or verification last exercised this archive (nil until the first exercise). | [optional] 
**Version** | Pointer to **string** | Version is the install version the archive belongs to (empty for rows recorded before the fact existed). | [optional] 

## Methods

### NewHandlersDatabaseBackupView

`func NewHandlersDatabaseBackupView() *HandlersDatabaseBackupView`

NewHandlersDatabaseBackupView instantiates a new HandlersDatabaseBackupView object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDatabaseBackupViewWithDefaults

`func NewHandlersDatabaseBackupViewWithDefaults() *HandlersDatabaseBackupView`

NewHandlersDatabaseBackupViewWithDefaults instantiates a new HandlersDatabaseBackupView object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDestinationRef

`func (o *HandlersDatabaseBackupView) GetDestinationRef() string`

GetDestinationRef returns the DestinationRef field if non-nil, zero value otherwise.

### GetDestinationRefOk

`func (o *HandlersDatabaseBackupView) GetDestinationRefOk() (*string, bool)`

GetDestinationRefOk returns a tuple with the DestinationRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinationRef

`func (o *HandlersDatabaseBackupView) SetDestinationRef(v string)`

SetDestinationRef sets DestinationRef field to given value.

### HasDestinationRef

`func (o *HandlersDatabaseBackupView) HasDestinationRef() bool`

HasDestinationRef returns a boolean if a field has been set.

### GetDigest

`func (o *HandlersDatabaseBackupView) GetDigest() string`

GetDigest returns the Digest field if non-nil, zero value otherwise.

### GetDigestOk

`func (o *HandlersDatabaseBackupView) GetDigestOk() (*string, bool)`

GetDigestOk returns a tuple with the Digest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDigest

`func (o *HandlersDatabaseBackupView) SetDigest(v string)`

SetDigest sets Digest field to given value.

### HasDigest

`func (o *HandlersDatabaseBackupView) HasDigest() bool`

HasDigest returns a boolean if a field has been set.

### GetKind

`func (o *HandlersDatabaseBackupView) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *HandlersDatabaseBackupView) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *HandlersDatabaseBackupView) SetKind(v string)`

SetKind sets Kind field to given value.

### HasKind

`func (o *HandlersDatabaseBackupView) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetObjectKey

`func (o *HandlersDatabaseBackupView) GetObjectKey() string`

GetObjectKey returns the ObjectKey field if non-nil, zero value otherwise.

### GetObjectKeyOk

`func (o *HandlersDatabaseBackupView) GetObjectKeyOk() (*string, bool)`

GetObjectKeyOk returns a tuple with the ObjectKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjectKey

`func (o *HandlersDatabaseBackupView) SetObjectKey(v string)`

SetObjectKey sets ObjectKey field to given value.

### HasObjectKey

`func (o *HandlersDatabaseBackupView) HasObjectKey() bool`

HasObjectKey returns a boolean if a field has been set.

### GetRestorable

`func (o *HandlersDatabaseBackupView) GetRestorable() bool`

GetRestorable returns the Restorable field if non-nil, zero value otherwise.

### GetRestorableOk

`func (o *HandlersDatabaseBackupView) GetRestorableOk() (*bool, bool)`

GetRestorableOk returns a tuple with the Restorable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestorable

`func (o *HandlersDatabaseBackupView) SetRestorable(v bool)`

SetRestorable sets Restorable field to given value.

### HasRestorable

`func (o *HandlersDatabaseBackupView) HasRestorable() bool`

HasRestorable returns a boolean if a field has been set.

### GetSizeBytes

`func (o *HandlersDatabaseBackupView) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *HandlersDatabaseBackupView) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *HandlersDatabaseBackupView) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.

### HasSizeBytes

`func (o *HandlersDatabaseBackupView) HasSizeBytes() bool`

HasSizeBytes returns a boolean if a field has been set.

### GetTakenAt

`func (o *HandlersDatabaseBackupView) GetTakenAt() string`

GetTakenAt returns the TakenAt field if non-nil, zero value otherwise.

### GetTakenAtOk

`func (o *HandlersDatabaseBackupView) GetTakenAtOk() (*string, bool)`

GetTakenAtOk returns a tuple with the TakenAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTakenAt

`func (o *HandlersDatabaseBackupView) SetTakenAt(v string)`

SetTakenAt sets TakenAt field to given value.

### HasTakenAt

`func (o *HandlersDatabaseBackupView) HasTakenAt() bool`

HasTakenAt returns a boolean if a field has been set.

### GetVerifiedAt

`func (o *HandlersDatabaseBackupView) GetVerifiedAt() string`

GetVerifiedAt returns the VerifiedAt field if non-nil, zero value otherwise.

### GetVerifiedAtOk

`func (o *HandlersDatabaseBackupView) GetVerifiedAtOk() (*string, bool)`

GetVerifiedAtOk returns a tuple with the VerifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedAt

`func (o *HandlersDatabaseBackupView) SetVerifiedAt(v string)`

SetVerifiedAt sets VerifiedAt field to given value.

### HasVerifiedAt

`func (o *HandlersDatabaseBackupView) HasVerifiedAt() bool`

HasVerifiedAt returns a boolean if a field has been set.

### GetVersion

`func (o *HandlersDatabaseBackupView) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *HandlersDatabaseBackupView) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *HandlersDatabaseBackupView) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *HandlersDatabaseBackupView) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


