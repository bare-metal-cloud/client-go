# \AgentAPI

All URIs are relative to *http://localhost:3001/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAgentInstallSh**](AgentAPI.md#GetAgentInstallSh) | **Get** /agent/install.sh | Get agent installation script
[**GetAgentManifests**](AgentAPI.md#GetAgentManifests) | **Get** /agent/manifests | Get agent installation manifest



## GetAgentInstallSh

> string GetAgentInstallSh(ctx).Mode(mode).Token(token).Execute()

Get agent installation script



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
	mode := "mode_example" // string | guard-reenroll renders the guard-key re-enrollment script for an already-installed machine (optional)
	token := "token_example" // string | Agent registration token (short token) — omit for the runtime-prompt script (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentAPI.GetAgentInstallSh(context.Background()).Mode(mode).Token(token).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentAPI.GetAgentInstallSh``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentInstallSh`: string
	fmt.Fprintf(os.Stdout, "Response from `AgentAPI.GetAgentInstallSh`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentInstallShRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **mode** | **string** | guard-reenroll renders the guard-key re-enrollment script for an already-installed machine | 
 **token** | **string** | Agent registration token (short token) — omit for the runtime-prompt script | 

### Return type

**string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAgentManifests

> string GetAgentManifests(ctx).Token(token).Name(name).Namespace(namespace).ImageTag(imageTag).GuardPubkey(guardPubkey).GuardRoster(guardRoster).Execute()

Get agent installation manifest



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
	token := "token_example" // string | Agent registration token (short token)
	name := "name_example" // string | Cluster name (optional)
	namespace := "namespace_example" // string | Namespace (default: bare-metal-agent) (optional)
	imageTag := "imageTag_example" // string | Agent image tag (default: the platform's configured released tag, AGENT_K8S_IMAGE_TAG; 'latest' stays available as an explicit override) (optional)
	guardPubkey := "guardPubkey_example" // string | Guard enrollment (BAR-8190): base64-std 32-byte Ed25519 PUBLIC key, browser-derived; substituted into the bootstrap Secret. Absent/empty boots the agent honestly unenrolled; malformed material refuses the render with 400 (optional)
	guardRoster := "guardRoster_example" // string | Guard enrollment (BAR-8190): comma-separated base64-std 32-byte Ed25519 public keys (the per-user mint roster); one malformed member refuses the whole roster with 400 (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentAPI.GetAgentManifests(context.Background()).Token(token).Name(name).Namespace(namespace).ImageTag(imageTag).GuardPubkey(guardPubkey).GuardRoster(guardRoster).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentAPI.GetAgentManifests``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentManifests`: string
	fmt.Fprintf(os.Stdout, "Response from `AgentAPI.GetAgentManifests`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentManifestsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **token** | **string** | Agent registration token (short token) | 
 **name** | **string** | Cluster name | 
 **namespace** | **string** | Namespace (default: bare-metal-agent) | 
 **imageTag** | **string** | Agent image tag (default: the platform&#39;s configured released tag, AGENT_K8S_IMAGE_TAG; &#39;latest&#39; stays available as an explicit override) | 
 **guardPubkey** | **string** | Guard enrollment (BAR-8190): base64-std 32-byte Ed25519 PUBLIC key, browser-derived; substituted into the bootstrap Secret. Absent/empty boots the agent honestly unenrolled; malformed material refuses the render with 400 | 
 **guardRoster** | **string** | Guard enrollment (BAR-8190): comma-separated base64-std 32-byte Ed25519 public keys (the per-user mint roster); one malformed member refuses the whole roster with 400 | 

### Return type

**string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

