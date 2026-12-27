# \DeployAPI

All URIs are relative to *http://localhost:3001/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetDeployDoor**](DeployAPI.md#GetDeployDoor) | **Get** /deploy/door | The pre-auth deploy door (URL-derived facts)



## GetDeployDoor

> map[string]interface{} GetDeployDoor(ctx).Repo(repo).Ref(ref).File(file).Execute()

The pre-auth deploy door (URL-derived facts)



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
	repo := "repo_example" // string | The repository URL (an allowlisted provider repo, e.g. https://github.com/acme/widgets)
	ref := "ref_example" // string | The git ref to deploy (branch, tag or SHA) (optional)
	file := "file_example" // string | Path of the blueprint file inside the repository (repo-root-relative) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DeployAPI.GetDeployDoor(context.Background()).Repo(repo).Ref(ref).File(file).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeployAPI.GetDeployDoor``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDeployDoor`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `DeployAPI.GetDeployDoor`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetDeployDoorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **repo** | **string** | The repository URL (an allowlisted provider repo, e.g. https://github.com/acme/widgets) | 
 **ref** | **string** | The git ref to deploy (branch, tag or SHA) | 
 **file** | **string** | Path of the blueprint file inside the repository (repo-root-relative) | 

### Return type

**map[string]interface{}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

