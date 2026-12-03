# EnginePublishAddressEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | Pointer to **string** | Address is the routable IP as reported on the node. | [optional] 
**Family** | Pointer to [**EnginePublishAddressFamily**](EnginePublishAddressFamily.md) | Family is the address family (the PublishAddressFamily vocabulary). | [optional] 
**Node** | Pointer to **string** | Node is the node reporting the address — the first reporter when several nodes share one address (the list is deduplicated). | [optional] 

## Methods

### NewEnginePublishAddressEntry

`func NewEnginePublishAddressEntry() *EnginePublishAddressEntry`

NewEnginePublishAddressEntry instantiates a new EnginePublishAddressEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnginePublishAddressEntryWithDefaults

`func NewEnginePublishAddressEntryWithDefaults() *EnginePublishAddressEntry`

NewEnginePublishAddressEntryWithDefaults instantiates a new EnginePublishAddressEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *EnginePublishAddressEntry) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *EnginePublishAddressEntry) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *EnginePublishAddressEntry) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *EnginePublishAddressEntry) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetFamily

`func (o *EnginePublishAddressEntry) GetFamily() EnginePublishAddressFamily`

GetFamily returns the Family field if non-nil, zero value otherwise.

### GetFamilyOk

`func (o *EnginePublishAddressEntry) GetFamilyOk() (*EnginePublishAddressFamily, bool)`

GetFamilyOk returns a tuple with the Family field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFamily

`func (o *EnginePublishAddressEntry) SetFamily(v EnginePublishAddressFamily)`

SetFamily sets Family field to given value.

### HasFamily

`func (o *EnginePublishAddressEntry) HasFamily() bool`

HasFamily returns a boolean if a field has been set.

### GetNode

`func (o *EnginePublishAddressEntry) GetNode() string`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *EnginePublishAddressEntry) GetNodeOk() (*string, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *EnginePublishAddressEntry) SetNode(v string)`

SetNode sets Node field to given value.

### HasNode

`func (o *EnginePublishAddressEntry) HasNode() bool`

HasNode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


