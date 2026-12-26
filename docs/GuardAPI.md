# \GuardAPI

All URIs are relative to *http://localhost:3001/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetClustersIdGuardMandates**](GuardAPI.md#GetClustersIdGuardMandates) | **Get** /clusters/{id}/guard-mandates | List an imported cluster&#39;s live standing mandates
[**GetClustersIdReapprovals**](GuardAPI.md#GetClustersIdReapprovals) | **Get** /clusters/{id}/reapprovals | List an imported cluster&#39;s pending re-approval asks
[**GetGuardTokensMintList**](GuardAPI.md#GetGuardTokensMintList) | **Get** /guard-tokens/mint-list | The served guard-token mint list
[**GetVirtualMachinesIdReapprovals**](GuardAPI.md#GetVirtualMachinesIdReapprovals) | **Get** /virtual-machines/{id}/reapprovals | List the VM&#39;s pending re-approval asks
[**PostClustersIdGuardMandatesOpIdRevoke**](GuardAPI.md#PostClustersIdGuardMandatesOpIdRevoke) | **Post** /clusters/{id}/guard-mandates/{opId}/revoke | Revoke a standing guard mandate on an imported cluster
[**PostClustersIdGuardTokens**](GuardAPI.md#PostClustersIdGuardTokens) | **Post** /clusters/{id}/guard-tokens | Store caller-minted guard op tokens for an imported cluster
[**PostClustersIdReapprovalsRidDismiss**](GuardAPI.md#PostClustersIdReapprovalsRidDismiss) | **Post** /clusters/{id}/reapprovals/{rid}/dismiss | Dismiss a re-approval ask on an imported cluster
[**PostVirtualMachinesIdGuardMandatesOpIdRevoke**](GuardAPI.md#PostVirtualMachinesIdGuardMandatesOpIdRevoke) | **Post** /virtual-machines/{id}/guard-mandates/{opId}/revoke | Revoke a standing guard mandate
[**PostVirtualMachinesIdGuardTokens**](GuardAPI.md#PostVirtualMachinesIdGuardTokens) | **Post** /virtual-machines/{id}/guard-tokens | Store caller-minted guard op tokens
[**PostVirtualMachinesIdReapprovalsRidDismiss**](GuardAPI.md#PostVirtualMachinesIdReapprovalsRidDismiss) | **Post** /virtual-machines/{id}/reapprovals/{rid}/dismiss | Dismiss a re-approval ask



## GetClustersIdGuardMandates

> map[string]interface{} GetClustersIdGuardMandates(ctx, id).Execute()

List an imported cluster's live standing mandates



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | Cluster ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.GetClustersIdGuardMandates(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.GetClustersIdGuardMandates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClustersIdGuardMandates`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.GetClustersIdGuardMandates`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Cluster ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClustersIdGuardMandatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**map[string]interface{}**

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetClustersIdReapprovals

> HandlersPendingReapprovalsResponse GetClustersIdReapprovals(ctx, id).Execute()

List an imported cluster's pending re-approval asks



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | Cluster ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.GetClustersIdReapprovals(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.GetClustersIdReapprovals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClustersIdReapprovals`: HandlersPendingReapprovalsResponse
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.GetClustersIdReapprovals`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Cluster ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClustersIdReapprovalsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HandlersPendingReapprovalsResponse**](HandlersPendingReapprovalsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetGuardTokensMintList

> HandlersGuardMintListResponse GetGuardTokensMintList(ctx).Execute()

The served guard-token mint list



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.GetGuardTokensMintList(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.GetGuardTokensMintList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetGuardTokensMintList`: HandlersGuardMintListResponse
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.GetGuardTokensMintList`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetGuardTokensMintListRequest struct via the builder pattern


### Return type

[**HandlersGuardMintListResponse**](HandlersGuardMintListResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetVirtualMachinesIdReapprovals

> HandlersPendingReapprovalsResponse GetVirtualMachinesIdReapprovals(ctx, id).Execute()

List the VM's pending re-approval asks



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | VM ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.GetVirtualMachinesIdReapprovals(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.GetVirtualMachinesIdReapprovals``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVirtualMachinesIdReapprovals`: HandlersPendingReapprovalsResponse
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.GetVirtualMachinesIdReapprovals`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | VM ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetVirtualMachinesIdReapprovalsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HandlersPendingReapprovalsResponse**](HandlersPendingReapprovalsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostClustersIdGuardMandatesOpIdRevoke

> map[string]string PostClustersIdGuardMandatesOpIdRevoke(ctx, id, opId).Execute()

Revoke a standing guard mandate on an imported cluster



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | Cluster ID
	opId := "opId_example" // string | The mandate's op_id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.PostClustersIdGuardMandatesOpIdRevoke(context.Background(), id, opId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.PostClustersIdGuardMandatesOpIdRevoke``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostClustersIdGuardMandatesOpIdRevoke`: map[string]string
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.PostClustersIdGuardMandatesOpIdRevoke`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Cluster ID | 
**opId** | **string** | The mandate&#39;s op_id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostClustersIdGuardMandatesOpIdRevokeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

**map[string]string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostClustersIdGuardTokens

> HandlersStoreGuardTokensResponse PostClustersIdGuardTokens(ctx, id).Body(body).Execute()

Store caller-minted guard op tokens for an imported cluster



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | Cluster ID
	body := *openapiclient.NewHandlersStoreGuardTokensRequest() // HandlersStoreGuardTokensRequest | The minted tokens

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.PostClustersIdGuardTokens(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.PostClustersIdGuardTokens``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostClustersIdGuardTokens`: HandlersStoreGuardTokensResponse
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.PostClustersIdGuardTokens`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Cluster ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostClustersIdGuardTokensRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**HandlersStoreGuardTokensRequest**](HandlersStoreGuardTokensRequest.md) | The minted tokens | 

### Return type

[**HandlersStoreGuardTokensResponse**](HandlersStoreGuardTokensResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostClustersIdReapprovalsRidDismiss

> map[string]string PostClustersIdReapprovalsRidDismiss(ctx, id, rid).Execute()

Dismiss a re-approval ask on an imported cluster



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | Cluster ID
	rid := "rid_example" // string | Re-approval ask id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.PostClustersIdReapprovalsRidDismiss(context.Background(), id, rid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.PostClustersIdReapprovalsRidDismiss``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostClustersIdReapprovalsRidDismiss`: map[string]string
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.PostClustersIdReapprovalsRidDismiss`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Cluster ID | 
**rid** | **string** | Re-approval ask id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostClustersIdReapprovalsRidDismissRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

**map[string]string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostVirtualMachinesIdGuardMandatesOpIdRevoke

> map[string]string PostVirtualMachinesIdGuardMandatesOpIdRevoke(ctx, id, opId).Execute()

Revoke a standing guard mandate



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | VM ID
	opId := "opId_example" // string | The mandate's op_id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.PostVirtualMachinesIdGuardMandatesOpIdRevoke(context.Background(), id, opId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.PostVirtualMachinesIdGuardMandatesOpIdRevoke``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostVirtualMachinesIdGuardMandatesOpIdRevoke`: map[string]string
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.PostVirtualMachinesIdGuardMandatesOpIdRevoke`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | VM ID | 
**opId** | **string** | The mandate&#39;s op_id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostVirtualMachinesIdGuardMandatesOpIdRevokeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

**map[string]string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostVirtualMachinesIdGuardTokens

> HandlersStoreGuardTokensResponse PostVirtualMachinesIdGuardTokens(ctx, id).Body(body).Execute()

Store caller-minted guard op tokens



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | VM ID
	body := *openapiclient.NewHandlersStoreGuardTokensRequest() // HandlersStoreGuardTokensRequest | The minted tokens

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.PostVirtualMachinesIdGuardTokens(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.PostVirtualMachinesIdGuardTokens``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostVirtualMachinesIdGuardTokens`: HandlersStoreGuardTokensResponse
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.PostVirtualMachinesIdGuardTokens`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | VM ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostVirtualMachinesIdGuardTokensRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**HandlersStoreGuardTokensRequest**](HandlersStoreGuardTokensRequest.md) | The minted tokens | 

### Return type

[**HandlersStoreGuardTokensResponse**](HandlersStoreGuardTokensResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostVirtualMachinesIdReapprovalsRidDismiss

> map[string]string PostVirtualMachinesIdReapprovalsRidDismiss(ctx, id, rid).Execute()

Dismiss a re-approval ask



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	id := int32(56) // int32 | VM ID
	rid := "rid_example" // string | Re-approval ask id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.GuardAPI.PostVirtualMachinesIdReapprovalsRidDismiss(context.Background(), id, rid).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GuardAPI.PostVirtualMachinesIdReapprovalsRidDismiss``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostVirtualMachinesIdReapprovalsRidDismiss`: map[string]string
	fmt.Fprintf(os.Stdout, "Response from `GuardAPI.PostVirtualMachinesIdReapprovalsRidDismiss`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | VM ID | 
**rid** | **string** | Re-approval ask id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostVirtualMachinesIdReapprovalsRidDismissRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

**map[string]string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

