# \AbuseAPI

All URIs are relative to *http://localhost:3001/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAdminAbuseReports**](AbuseAPI.md#GetAdminAbuseReports) | **Get** /admin/abuse/reports | List abuse-report queue items
[**GetAdminAbuseReportsId**](AbuseAPI.md#GetAdminAbuseReportsId) | **Get** /admin/abuse/reports/{id} | Get one abuse-report queue item
[**GetAdminAbuseSummary**](AbuseAPI.md#GetAdminAbuseSummary) | **Get** /admin/abuse/summary | Staff abuse queue summary
[**PostAbuseReports**](AbuseAPI.md#PostAbuseReports) | **Post** /abuse/reports | Report an abusive application address
[**PostAdminAbuseAddressesAddressRestore**](AbuseAPI.md#PostAdminAbuseAddressesAddressRestore) | **Post** /admin/abuse/addresses/{address}/restore | Restore a suspended app address
[**PostAdminAbuseAddressesAddressSuspend**](AbuseAPI.md#PostAdminAbuseAddressesAddressSuspend) | **Post** /admin/abuse/addresses/{address}/suspend | Suspend an app address
[**PostAdminAbuseOrgsOrgIdRestore**](AbuseAPI.md#PostAdminAbuseOrgsOrgIdRestore) | **Post** /admin/abuse/orgs/{org_id}/restore | Restore a suspended org
[**PostAdminAbuseOrgsOrgIdSuspend**](AbuseAPI.md#PostAdminAbuseOrgsOrgIdSuspend) | **Post** /admin/abuse/orgs/{org_id}/suspend | Suspend an org
[**PostAdminAbuseReportsIdCheck**](AbuseAPI.md#PostAdminAbuseReportsIdCheck) | **Post** /admin/abuse/reports/{id}/check | Check a report&#39;s evidence
[**PostAdminAbuseReportsIdDismiss**](AbuseAPI.md#PostAdminAbuseReportsIdDismiss) | **Post** /admin/abuse/reports/{id}/dismiss | Dismiss a report



## GetAdminAbuseReports

> HandlersAbuseReportListResponse GetAdminAbuseReports(ctx).Status(status).Source(source).OrgId(orgId).Page(page).PageSize(pageSize).Execute()

List abuse-report queue items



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
	status := "status_example" // string | Filter by status (open, reviewing, actioned, dismissed) (optional)
	source := "source_example" // string | Filter by source (web, mail, safe_browsing, feed, staff) (optional)
	orgId := int32(56) // int32 | Filter by owning org (optional)
	page := int32(56) // int32 | Page number (default 1) (optional)
	pageSize := int32(56) // int32 | Page size (default 50, max 200) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.GetAdminAbuseReports(context.Background()).Status(status).Source(source).OrgId(orgId).Page(page).PageSize(pageSize).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.GetAdminAbuseReports``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdminAbuseReports`: HandlersAbuseReportListResponse
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.GetAdminAbuseReports`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetAdminAbuseReportsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **status** | **string** | Filter by status (open, reviewing, actioned, dismissed) | 
 **source** | **string** | Filter by source (web, mail, safe_browsing, feed, staff) | 
 **orgId** | **int32** | Filter by owning org | 
 **page** | **int32** | Page number (default 1) | 
 **pageSize** | **int32** | Page size (default 50, max 200) | 

### Return type

[**HandlersAbuseReportListResponse**](HandlersAbuseReportListResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAdminAbuseReportsId

> ModelsAppAbuseReport GetAdminAbuseReportsId(ctx, id).Execute()

Get one abuse-report queue item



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
	id := int32(56) // int32 | Report id

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.GetAdminAbuseReportsId(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.GetAdminAbuseReportsId``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdminAbuseReportsId`: ModelsAppAbuseReport
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.GetAdminAbuseReportsId`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Report id | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAdminAbuseReportsIdRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ModelsAppAbuseReport**](ModelsAppAbuseReport.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAdminAbuseSummary

> HandlersAbuseQueueSummaryResponse GetAdminAbuseSummary(ctx).Execute()

Staff abuse queue summary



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
	resp, r, err := apiClient.AbuseAPI.GetAdminAbuseSummary(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.GetAdminAbuseSummary``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdminAbuseSummary`: HandlersAbuseQueueSummaryResponse
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.GetAdminAbuseSummary`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetAdminAbuseSummaryRequest struct via the builder pattern


### Return type

[**HandlersAbuseQueueSummaryResponse**](HandlersAbuseQueueSummaryResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAbuseReports

> map[string]interface{} PostAbuseReports(ctx).Body(body).Execute()

Report an abusive application address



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
	body := *openapiclient.NewHandlersAbuseReportBody() // HandlersAbuseReportBody | The report

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAbuseReports(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAbuseReports``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAbuseReports`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAbuseReports`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPostAbuseReportsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**HandlersAbuseReportBody**](HandlersAbuseReportBody.md) | The report | 

### Return type

**map[string]interface{}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAdminAbuseAddressesAddressRestore

> ModelsAppSuspension PostAdminAbuseAddressesAddressRestore(ctx, address).Body(body).Execute()

Restore a suspended app address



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
	address := "address_example" // string | App host (or URL) under the platform apps domain
	body := map[string]interface{}{ ... } // map[string]interface{} | Decision note

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseAddressesAddressRestore(context.Background(), address).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseAddressesAddressRestore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseAddressesAddressRestore`: ModelsAppSuspension
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseAddressesAddressRestore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**address** | **string** | App host (or URL) under the platform apps domain | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseAddressesAddressRestoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** | Decision note | 

### Return type

[**ModelsAppSuspension**](ModelsAppSuspension.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAdminAbuseAddressesAddressSuspend

> ModelsAppSuspension PostAdminAbuseAddressesAddressSuspend(ctx, address).Body(body).Execute()

Suspend an app address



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
	address := "address_example" // string | App host (or URL) under the platform apps domain
	body := map[string]interface{}{ ... } // map[string]interface{} | Decision note; optional queue_item_id to action

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseAddressesAddressSuspend(context.Background(), address).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseAddressesAddressSuspend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseAddressesAddressSuspend`: ModelsAppSuspension
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseAddressesAddressSuspend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**address** | **string** | App host (or URL) under the platform apps domain | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseAddressesAddressSuspendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** | Decision note; optional queue_item_id to action | 

### Return type

[**ModelsAppSuspension**](ModelsAppSuspension.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAdminAbuseOrgsOrgIdRestore

> ModelsAppSuspension PostAdminAbuseOrgsOrgIdRestore(ctx, orgId).Body(body).Execute()

Restore a suspended org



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
	orgId := int32(56) // int32 | Org id
	body := map[string]interface{}{ ... } // map[string]interface{} | Decision note

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseOrgsOrgIdRestore(context.Background(), orgId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseOrgsOrgIdRestore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseOrgsOrgIdRestore`: ModelsAppSuspension
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseOrgsOrgIdRestore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **int32** | Org id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseOrgsOrgIdRestoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** | Decision note | 

### Return type

[**ModelsAppSuspension**](ModelsAppSuspension.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAdminAbuseOrgsOrgIdSuspend

> ModelsAppSuspension PostAdminAbuseOrgsOrgIdSuspend(ctx, orgId).Body(body).Execute()

Suspend an org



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
	orgId := int32(56) // int32 | Org id
	body := map[string]interface{}{ ... } // map[string]interface{} | Decision note; optional queue_item_id to action

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseOrgsOrgIdSuspend(context.Background(), orgId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseOrgsOrgIdSuspend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseOrgsOrgIdSuspend`: ModelsAppSuspension
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseOrgsOrgIdSuspend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **int32** | Org id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseOrgsOrgIdSuspendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** | Decision note; optional queue_item_id to action | 

### Return type

[**ModelsAppSuspension**](ModelsAppSuspension.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAdminAbuseReportsIdCheck

> ModelsAppAbuseReport PostAdminAbuseReportsIdCheck(ctx, id).Body(body).Execute()

Check a report's evidence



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
	id := int32(56) // int32 | Abuse report id
	body := map[string]interface{}{ ... } // map[string]interface{} | Ticket reference

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseReportsIdCheck(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseReportsIdCheck``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseReportsIdCheck`: ModelsAppAbuseReport
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseReportsIdCheck`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Abuse report id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseReportsIdCheckRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** | Ticket reference | 

### Return type

[**ModelsAppAbuseReport**](ModelsAppAbuseReport.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PostAdminAbuseReportsIdDismiss

> ModelsAppAbuseReport PostAdminAbuseReportsIdDismiss(ctx, id).Body(body).Execute()

Dismiss a report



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
	id := int32(56) // int32 | Abuse report id
	body := map[string]interface{}{ ... } // map[string]interface{} | Decision note

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseReportsIdDismiss(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseReportsIdDismiss``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseReportsIdDismiss`: ModelsAppAbuseReport
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseReportsIdDismiss`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Abuse report id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseReportsIdDismissRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** | Decision note | 

### Return type

[**ModelsAppAbuseReport**](ModelsAppAbuseReport.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

