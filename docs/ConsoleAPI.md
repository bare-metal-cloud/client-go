# \ConsoleAPI

All URIs are relative to *http://localhost:3001/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetVmsIdTerminalProbe**](ConsoleAPI.md#GetVmsIdTerminalProbe) | **Get** /vms/{id}/terminal/probe | Pre-flight the BYOV VM console terminal websocket
[**PostVmsIdConsoleDevMode**](ConsoleAPI.md#PostVmsIdConsoleDevMode) | **Post** /vms/{id}/console/dev-mode | Record VM Console developer-mode toggle (audit only)



## GetVmsIdTerminalProbe

> map[string]interface{} GetVmsIdTerminalProbe(ctx, id).XOrgID(xOrgID).OrgId(orgId).XProjectId(xProjectId).ProjectId(projectId).Execute()

Pre-flight the BYOV VM console terminal websocket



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
	id := int32(56) // int32 | Virtual Machine id
	xOrgID := int32(56) // int32 | Organization selector for Bearer callers; without it the default org applies (session callers resolve the org from the session) (optional)
	orgId := int32(56) // int32 | Organization selector read on session (cookie) requests only — Bearer callers ignore it and take X-Org-ID, else the default org (optional)
	xProjectId := int32(56) // int32 | Project selector (Bearer callers; narrows the VM lookup to one project) (optional)
	projectId := int32(56) // int32 | Project selector — narrows the VM lookup to one project (X-Project-Id is its header twin) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ConsoleAPI.GetVmsIdTerminalProbe(context.Background(), id).XOrgID(xOrgID).OrgId(orgId).XProjectId(xProjectId).ProjectId(projectId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConsoleAPI.GetVmsIdTerminalProbe``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetVmsIdTerminalProbe`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `ConsoleAPI.GetVmsIdTerminalProbe`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Virtual Machine id | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetVmsIdTerminalProbeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **xOrgID** | **int32** | Organization selector for Bearer callers; without it the default org applies (session callers resolve the org from the session) | 
 **orgId** | **int32** | Organization selector read on session (cookie) requests only — Bearer callers ignore it and take X-Org-ID, else the default org | 
 **xProjectId** | **int32** | Project selector (Bearer callers; narrows the VM lookup to one project) | 
 **projectId** | **int32** | Project selector — narrows the VM lookup to one project (X-Project-Id is its header twin) | 

### Return type

**map[string]interface{}**

### Authorization

[CookieAuth](../README.md#CookieAuth), [BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostVmsIdConsoleDevMode

> PostVmsIdConsoleDevMode(ctx, id).Body(body).Execute()

Record VM Console developer-mode toggle (audit only)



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
	id := int32(56) // int32 | Virtual Machine id
	body := *openapiclient.NewHandlersVMConsoleDevModeRequest() // HandlersVMConsoleDevModeRequest | Dev mode payload

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ConsoleAPI.PostVmsIdConsoleDevMode(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ConsoleAPI.PostVmsIdConsoleDevMode``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Virtual Machine id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostVmsIdConsoleDevModeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**HandlersVMConsoleDevModeRequest**](HandlersVMConsoleDevModeRequest.md) | Dev mode payload | 

### Return type

 (empty response body)

### Authorization

[CookieAuth](../README.md#CookieAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

