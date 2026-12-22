# HandlersDeploykitResolveRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ArrivalInstance** | Pointer to **string** |  | [optional] 
**ArrivalKind** | Pointer to **string** | Arrival is the generic arrival pick (\&quot;public\&quot; | \&quot;tunnel\&quot;) with its optional addon instance sub-choice; ZoneID is the registry pick. | [optional] 
**Blueprint** | Pointer to [**HandlersInstallBlueprintSelection**](HandlersInstallBlueprintSelection.md) | Blueprint is the deploy wizard&#39;s ORIGINALLY SELECTED source (epic 165 story 165.5 — additive and omitempty): the repo + ref + file the card resolved, persisted at install time so the update flow re-derives from the SAME selection (the never-silently-switch- files law). Absent on every pre-165.5 request. | [optional] 
**Bundle** | Pointer to [**BundleRef**](BundleRef.md) |  | [optional] 
**Facts** | Pointer to [**EngineContextFacts**](EngineContextFacts.md) |  | [optional] 
**Image** | Pointer to [**HandlersImageInstallRequest**](HandlersImageInstallRequest.md) |  | [optional] 
**Input** | Pointer to **map[string]interface{}** |  | [optional] 
**Source** | Pointer to **string** | Source discriminates the install path (BAR-13695, Path B of BAR-12589 — additive and omitempty: every pre-BAR-13695 request decodes to the absent catalog path, byte-identical behavior). The only served value today is \&quot;image\&quot;: the digest-pinned public image arm, where the SERVER authors the bundle document in memory through the same resolve and the same worker as a catalog install — one route, no second path. Image carries the arm&#39;s request block. | [optional] 
**Strategy** | Pointer to [**BuilderDeployStrategy**](BuilderDeployStrategy.md) | Strategy is the wizard&#39;s rollout declaration (BAR-5963, FR-K-9 / FR-R-3 — additive and omitempty): the same rolling/canary body the CLI deploy route accepts. Resolve validates it and writes nothing (resolve stays pure); install normalizes it at the closed grammar gate and carries it into the build leg&#39;s dispatch, so the attempt ledger row records what the picker declared. Absent on every pre-BAR-5963 request — the rolling default, unchanged. | [optional] 
**Target** | Pointer to **string** |  | [optional] 
**ZoneId** | Pointer to **int32** |  | [optional] 

## Methods

### NewHandlersDeploykitResolveRequest

`func NewHandlersDeploykitResolveRequest() *HandlersDeploykitResolveRequest`

NewHandlersDeploykitResolveRequest instantiates a new HandlersDeploykitResolveRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHandlersDeploykitResolveRequestWithDefaults

`func NewHandlersDeploykitResolveRequestWithDefaults() *HandlersDeploykitResolveRequest`

NewHandlersDeploykitResolveRequestWithDefaults instantiates a new HandlersDeploykitResolveRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArrivalInstance

`func (o *HandlersDeploykitResolveRequest) GetArrivalInstance() string`

GetArrivalInstance returns the ArrivalInstance field if non-nil, zero value otherwise.

### GetArrivalInstanceOk

`func (o *HandlersDeploykitResolveRequest) GetArrivalInstanceOk() (*string, bool)`

GetArrivalInstanceOk returns a tuple with the ArrivalInstance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArrivalInstance

`func (o *HandlersDeploykitResolveRequest) SetArrivalInstance(v string)`

SetArrivalInstance sets ArrivalInstance field to given value.

### HasArrivalInstance

`func (o *HandlersDeploykitResolveRequest) HasArrivalInstance() bool`

HasArrivalInstance returns a boolean if a field has been set.

### GetArrivalKind

`func (o *HandlersDeploykitResolveRequest) GetArrivalKind() string`

GetArrivalKind returns the ArrivalKind field if non-nil, zero value otherwise.

### GetArrivalKindOk

`func (o *HandlersDeploykitResolveRequest) GetArrivalKindOk() (*string, bool)`

GetArrivalKindOk returns a tuple with the ArrivalKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArrivalKind

`func (o *HandlersDeploykitResolveRequest) SetArrivalKind(v string)`

SetArrivalKind sets ArrivalKind field to given value.

### HasArrivalKind

`func (o *HandlersDeploykitResolveRequest) HasArrivalKind() bool`

HasArrivalKind returns a boolean if a field has been set.

### GetBlueprint

`func (o *HandlersDeploykitResolveRequest) GetBlueprint() HandlersInstallBlueprintSelection`

GetBlueprint returns the Blueprint field if non-nil, zero value otherwise.

### GetBlueprintOk

`func (o *HandlersDeploykitResolveRequest) GetBlueprintOk() (*HandlersInstallBlueprintSelection, bool)`

GetBlueprintOk returns a tuple with the Blueprint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlueprint

`func (o *HandlersDeploykitResolveRequest) SetBlueprint(v HandlersInstallBlueprintSelection)`

SetBlueprint sets Blueprint field to given value.

### HasBlueprint

`func (o *HandlersDeploykitResolveRequest) HasBlueprint() bool`

HasBlueprint returns a boolean if a field has been set.

### GetBundle

`func (o *HandlersDeploykitResolveRequest) GetBundle() BundleRef`

GetBundle returns the Bundle field if non-nil, zero value otherwise.

### GetBundleOk

`func (o *HandlersDeploykitResolveRequest) GetBundleOk() (*BundleRef, bool)`

GetBundleOk returns a tuple with the Bundle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBundle

`func (o *HandlersDeploykitResolveRequest) SetBundle(v BundleRef)`

SetBundle sets Bundle field to given value.

### HasBundle

`func (o *HandlersDeploykitResolveRequest) HasBundle() bool`

HasBundle returns a boolean if a field has been set.

### GetFacts

`func (o *HandlersDeploykitResolveRequest) GetFacts() EngineContextFacts`

GetFacts returns the Facts field if non-nil, zero value otherwise.

### GetFactsOk

`func (o *HandlersDeploykitResolveRequest) GetFactsOk() (*EngineContextFacts, bool)`

GetFactsOk returns a tuple with the Facts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacts

`func (o *HandlersDeploykitResolveRequest) SetFacts(v EngineContextFacts)`

SetFacts sets Facts field to given value.

### HasFacts

`func (o *HandlersDeploykitResolveRequest) HasFacts() bool`

HasFacts returns a boolean if a field has been set.

### GetImage

`func (o *HandlersDeploykitResolveRequest) GetImage() HandlersImageInstallRequest`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *HandlersDeploykitResolveRequest) GetImageOk() (*HandlersImageInstallRequest, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *HandlersDeploykitResolveRequest) SetImage(v HandlersImageInstallRequest)`

SetImage sets Image field to given value.

### HasImage

`func (o *HandlersDeploykitResolveRequest) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetInput

`func (o *HandlersDeploykitResolveRequest) GetInput() map[string]interface{}`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *HandlersDeploykitResolveRequest) GetInputOk() (*map[string]interface{}, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *HandlersDeploykitResolveRequest) SetInput(v map[string]interface{})`

SetInput sets Input field to given value.

### HasInput

`func (o *HandlersDeploykitResolveRequest) HasInput() bool`

HasInput returns a boolean if a field has been set.

### GetSource

`func (o *HandlersDeploykitResolveRequest) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *HandlersDeploykitResolveRequest) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *HandlersDeploykitResolveRequest) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *HandlersDeploykitResolveRequest) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetStrategy

`func (o *HandlersDeploykitResolveRequest) GetStrategy() BuilderDeployStrategy`

GetStrategy returns the Strategy field if non-nil, zero value otherwise.

### GetStrategyOk

`func (o *HandlersDeploykitResolveRequest) GetStrategyOk() (*BuilderDeployStrategy, bool)`

GetStrategyOk returns a tuple with the Strategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrategy

`func (o *HandlersDeploykitResolveRequest) SetStrategy(v BuilderDeployStrategy)`

SetStrategy sets Strategy field to given value.

### HasStrategy

`func (o *HandlersDeploykitResolveRequest) HasStrategy() bool`

HasStrategy returns a boolean if a field has been set.

### GetTarget

`func (o *HandlersDeploykitResolveRequest) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *HandlersDeploykitResolveRequest) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *HandlersDeploykitResolveRequest) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *HandlersDeploykitResolveRequest) HasTarget() bool`

HasTarget returns a boolean if a field has been set.

### GetZoneId

`func (o *HandlersDeploykitResolveRequest) GetZoneId() int32`

GetZoneId returns the ZoneId field if non-nil, zero value otherwise.

### GetZoneIdOk

`func (o *HandlersDeploykitResolveRequest) GetZoneIdOk() (*int32, bool)`

GetZoneIdOk returns a tuple with the ZoneId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZoneId

`func (o *HandlersDeploykitResolveRequest) SetZoneId(v int32)`

SetZoneId sets ZoneId field to given value.

### HasZoneId

`func (o *HandlersDeploykitResolveRequest) HasZoneId() bool`

HasZoneId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


