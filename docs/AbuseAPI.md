# \AbuseAPI

All URIs are relative to *http://localhost:3001/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAdminAbuseReports**](AbuseAPI.md#GetAdminAbuseReports) | **Get** /admin/abuse/reports | List abuse-report queue items
[**GetAdminAbuseReportsId**](AbuseAPI.md#GetAdminAbuseReportsId) | **Get** /admin/abuse/reports/{id} | Get one abuse-report queue item
[**GetAdminAbuseReportsIdHistory**](AbuseAPI.md#GetAdminAbuseReportsIdHistory) | **Get** /admin/abuse/reports/{id}/history | A queue item&#39;s history
[**GetAdminAbuseSummary**](AbuseAPI.md#GetAdminAbuseSummary) | **Get** /admin/abuse/summary | Staff abuse queue summary
[**GetSuspendedPage**](AbuseAPI.md#GetSuspendedPage) | **Get** /suspended-page | The suspended-app-address page
[**PostAbuseReports**](AbuseAPI.md#PostAbuseReports) | **Post** /abuse/reports | Report an abusive application address
[**PostAdminAbuseAddressesAddressRestore**](AbuseAPI.md#PostAdminAbuseAddressesAddressRestore) | **Post** /admin/abuse/addresses/{address}/restore | Restore a suspended app address
[**PostAdminAbuseAddressesAddressSuspend**](AbuseAPI.md#PostAdminAbuseAddressesAddressSuspend) | **Post** /admin/abuse/addresses/{address}/suspend | Suspend an app address
[**PostAdminAbuseOrgsOrgIdRestore**](AbuseAPI.md#PostAdminAbuseOrgsOrgIdRestore) | **Post** /admin/abuse/orgs/{org_id}/restore | Restore a suspended org&#39;s app addresses
[**PostAdminAbuseOrgsOrgIdSuspend**](AbuseAPI.md#PostAdminAbuseOrgsOrgIdSuspend) | **Post** /admin/abuse/orgs/{org_id}/suspend | Suspend an org&#39;s app addresses
[**PostAdminAbuseReportsIdCheck**](AbuseAPI.md#PostAdminAbuseReportsIdCheck) | **Post** /admin/abuse/reports/{id}/check | Check a report&#39;s evidence
[**PostAdminAbuseReportsIdDismiss**](AbuseAPI.md#PostAdminAbuseReportsIdDismiss) | **Post** /admin/abuse/reports/{id}/dismiss | Dismiss a report
[**PostAdminAbuseReportsIdEvidenceView**](AbuseAPI.md#PostAdminAbuseReportsIdEvidenceView) | **Post** /admin/abuse/reports/{id}/evidence-view | Record an evidence view
[**PostAdminAbuseReportsIdFetch**](AbuseAPI.md#PostAdminAbuseReportsIdFetch) | **Post** /admin/abuse/reports/{id}/fetch | Check now: fetch the reported address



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


## GetAdminAbuseReportsIdHistory

> HandlersAbuseHistoryResponse GetAdminAbuseReportsIdHistory(ctx, id).Execute()

A queue item's history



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.GetAdminAbuseReportsIdHistory(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.GetAdminAbuseReportsIdHistory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAdminAbuseReportsIdHistory`: HandlersAbuseHistoryResponse
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.GetAdminAbuseReportsIdHistory`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Abuse report id | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAdminAbuseReportsIdHistoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HandlersAbuseHistoryResponse**](HandlersAbuseHistoryResponse.md)

### Authorization

No authorization required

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


## GetSuspendedPage

> string GetSuspendedPage(ctx).Hostname(hostname).Execute()

The suspended-app-address page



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
	hostname := "hostname_example" // string | the suspended app address

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.GetSuspendedPage(context.Background()).Hostname(hostname).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.GetSuspendedPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSuspendedPage`: string
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.GetSuspendedPage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetSuspendedPageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostname** | **string** | the suspended app address | 

### Return type

**string**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html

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

> map[string]interface{} PostAdminAbuseAddressesAddressRestore(ctx, address).Body(body).Execute()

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
	address := "address_example" // string | The app address (host, or a URL whose host is used)
	body := *openapiclient.NewHandlersAppRestoreBody() // HandlersAppRestoreBody | The optional restore note

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseAddressesAddressRestore(context.Background(), address).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseAddressesAddressRestore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseAddressesAddressRestore`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseAddressesAddressRestore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**address** | **string** | The app address (host, or a URL whose host is used) | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseAddressesAddressRestoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**HandlersAppRestoreBody**](HandlersAppRestoreBody.md) | The optional restore note | 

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


## PostAdminAbuseAddressesAddressSuspend

> map[string]interface{} PostAdminAbuseAddressesAddressSuspend(ctx, address).Body(body).Execute()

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
	address := "address_example" // string | The app address (host, or a URL whose host is used)
	body := *openapiclient.NewHandlersAppSuspendBody() // HandlersAppSuspendBody | The suspension

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseAddressesAddressSuspend(context.Background(), address).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseAddressesAddressSuspend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseAddressesAddressSuspend`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseAddressesAddressSuspend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**address** | **string** | The app address (host, or a URL whose host is used) | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseAddressesAddressSuspendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**HandlersAppSuspendBody**](HandlersAppSuspendBody.md) | The suspension | 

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


## PostAdminAbuseOrgsOrgIdRestore

> map[string]interface{} PostAdminAbuseOrgsOrgIdRestore(ctx, orgId).Body(body).Execute()

Restore a suspended org's app addresses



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
	orgId := int32(56) // int32 | Organization id
	body := *openapiclient.NewHandlersAppRestoreBody() // HandlersAppRestoreBody | The optional restore note

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseOrgsOrgIdRestore(context.Background(), orgId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseOrgsOrgIdRestore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseOrgsOrgIdRestore`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseOrgsOrgIdRestore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **int32** | Organization id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseOrgsOrgIdRestoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**HandlersAppRestoreBody**](HandlersAppRestoreBody.md) | The optional restore note | 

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


## PostAdminAbuseOrgsOrgIdSuspend

> map[string]interface{} PostAdminAbuseOrgsOrgIdSuspend(ctx, orgId).Body(body).Execute()

Suspend an org's app addresses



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
	orgId := int32(56) // int32 | Organization id
	body := *openapiclient.NewHandlersAppSuspendBody() // HandlersAppSuspendBody | The suspension

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseOrgsOrgIdSuspend(context.Background(), orgId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseOrgsOrgIdSuspend``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseOrgsOrgIdSuspend`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseOrgsOrgIdSuspend`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**orgId** | **int32** | Organization id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseOrgsOrgIdSuspendRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**HandlersAppSuspendBody**](HandlersAppSuspendBody.md) | The suspension | 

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


## PostAdminAbuseReportsIdEvidenceView

> map[string]interface{} PostAdminAbuseReportsIdEvidenceView(ctx, id).Body(body).Execute()

Record an evidence view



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
	body := map[string]interface{}{ ... } // map[string]interface{} | What was opened and the ticket reference (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseReportsIdEvidenceView(context.Background(), id).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseReportsIdEvidenceView``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseReportsIdEvidenceView`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseReportsIdEvidenceView`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Abuse report id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseReportsIdEvidenceViewRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | **map[string]interface{}** | What was opened and the ticket reference | 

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


## PostAdminAbuseReportsIdFetch

> HandlersAbuseFetchResponse PostAdminAbuseReportsIdFetch(ctx, id).Execute()

Check now: fetch the reported address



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AbuseAPI.PostAdminAbuseReportsIdFetch(context.Background(), id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AbuseAPI.PostAdminAbuseReportsIdFetch``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PostAdminAbuseReportsIdFetch`: HandlersAbuseFetchResponse
	fmt.Fprintf(os.Stdout, "Response from `AbuseAPI.PostAdminAbuseReportsIdFetch`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**id** | **int32** | Abuse report id | 

### Other Parameters

Other parameters are passed through a pointer to a apiPostAdminAbuseReportsIdFetchRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HandlersAbuseFetchResponse**](HandlersAbuseFetchResponse.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

