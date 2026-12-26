# \AgentAdminAPI

All URIs are relative to *http://localhost:3001/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PostAgentsIdPause**](AgentAdminAPI.md#PostAgentsIdPause) | **Post** /agents/{id}/pause | Pause an agent
[**PostAgentsIdReinstallToken**](AgentAdminAPI.md#PostAgentsIdReinstallToken) | **Post** /agents/{id}/reinstall-token | Mint a reinstall token for an agent
[**PostAgentsIdResume**](AgentAdminAPI.md#PostAgentsIdResume) | **Post** /agents/{id}/resume | Resume a paused agent
[**PostAgentsIdRevoke**](AgentAdminAPI.md#PostAgentsIdRevoke) | **Post** /agents/{id}/revoke | Revoke an agent (compromise kill-switch)
[**PostAgentsIdRotateKey**](AgentAdminAPI.md#PostAgentsIdRotateKey) | **Post** /agents/{id}/rotate-key | Rotate an agent&#39;s key



## PostAgentsIdPause

> map[string]interface{} PostAgentsIdPause(ctx, id).Execute()

Pause an agent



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
	id := int32(56) // int32 | Agent DB id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentAdminAPI.PostAgentsIdPause(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentAdminAPI.PostAgentsIdPause``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAgentsIdPause`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AgentAdminAPI.PostAgentsIdPause`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Agent DB id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAgentsIdPauseRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**map[string]interface{}**

### Authorization

[CookieAuth](../README.md#CookieAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAgentsIdReinstallToken

> map[string]interface{} PostAgentsIdReinstallToken(ctx, id).Execute()

Mint a reinstall token for an agent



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
	id := int32(56) // int32 | Agent DB id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentAdminAPI.PostAgentsIdReinstallToken(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentAdminAPI.PostAgentsIdReinstallToken``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAgentsIdReinstallToken`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AgentAdminAPI.PostAgentsIdReinstallToken`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Agent DB id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAgentsIdReinstallTokenRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**map[string]interface{}**

### Authorization

[CookieAuth](../README.md#CookieAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAgentsIdResume

> map[string]interface{} PostAgentsIdResume(ctx, id).Execute()

Resume a paused agent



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
	id := int32(56) // int32 | Agent DB id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentAdminAPI.PostAgentsIdResume(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentAdminAPI.PostAgentsIdResume``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAgentsIdResume`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AgentAdminAPI.PostAgentsIdResume`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Agent DB id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAgentsIdResumeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**map[string]interface{}**

### Authorization

[CookieAuth](../README.md#CookieAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAgentsIdRevoke

> map[string]interface{} PostAgentsIdRevoke(ctx, id).Execute()

Revoke an agent (compromise kill-switch)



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
	id := int32(56) // int32 | Agent DB id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentAdminAPI.PostAgentsIdRevoke(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentAdminAPI.PostAgentsIdRevoke``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAgentsIdRevoke`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AgentAdminAPI.PostAgentsIdRevoke`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Agent DB id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAgentsIdRevokeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**map[string]interface{}**

### Authorization

[CookieAuth](../README.md#CookieAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAgentsIdRotateKey

> map[string]interface{} PostAgentsIdRotateKey(ctx, id).Execute()

Rotate an agent's key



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
	id := int32(56) // int32 | Agent DB id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentAdminAPI.PostAgentsIdRotateKey(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentAdminAPI.PostAgentsIdRotateKey``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAgentsIdRotateKey`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AgentAdminAPI.PostAgentsIdRotateKey`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Agent DB id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAgentsIdRotateKeyRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**map[string]interface{}**

### Authorization

[CookieAuth](../README.md#CookieAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

