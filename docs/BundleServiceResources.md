# BundleServiceResources

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Limits** | Pointer to [**BundleServiceQuantity**](BundleServiceQuantity.md) | Limits is the maximum the container may consume. | [optional] 
**Requests** | Pointer to [**BundleServiceQuantity**](BundleServiceQuantity.md) | Requests is the scheduling reservation (compose calls the key \&quot;reservations\&quot;; the Go/JSON name follows the k8s consumer). | [optional] 

## Methods

### NewBundleServiceResources

`func NewBundleServiceResources() *BundleServiceResources`

NewBundleServiceResources instantiates a new BundleServiceResources object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBundleServiceResourcesWithDefaults

`func NewBundleServiceResourcesWithDefaults() *BundleServiceResources`

NewBundleServiceResourcesWithDefaults instantiates a new BundleServiceResources object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimits

`func (o *BundleServiceResources) GetLimits() BundleServiceQuantity`

GetLimits returns the Limits field if non-nil, zero value otherwise.

### GetLimitsOk

`func (o *BundleServiceResources) GetLimitsOk() (*BundleServiceQuantity, bool)`

GetLimitsOk returns a tuple with the Limits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimits

`func (o *BundleServiceResources) SetLimits(v BundleServiceQuantity)`

SetLimits sets Limits field to given value.

### HasLimits

`func (o *BundleServiceResources) HasLimits() bool`

HasLimits returns a boolean if a field has been set.

### GetRequests

`func (o *BundleServiceResources) GetRequests() BundleServiceQuantity`

GetRequests returns the Requests field if non-nil, zero value otherwise.

### GetRequestsOk

`func (o *BundleServiceResources) GetRequestsOk() (*BundleServiceQuantity, bool)`

GetRequestsOk returns a tuple with the Requests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequests

`func (o *BundleServiceResources) SetRequests(v BundleServiceQuantity)`

SetRequests sets Requests field to given value.

### HasRequests

`func (o *BundleServiceResources) HasRequests() bool`

HasRequests returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


