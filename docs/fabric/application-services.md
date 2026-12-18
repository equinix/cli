# equinix fabric application-services

Manage application-services resources

Commands for managing application-services resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-app-service](#create-app-service) | Create Service |
| [delete-app-service-by-uuid](#delete-app-service-by-uuid) | Delete Service |
| [get-app-service-by-uuid](#get-app-service-by-uuid) | Get Service |
| [get-attached-app-links-by-app-service-id](#get-attached-app-links-by-app-service-id) | Get Attached Links for Service |
| [get-attached-app-subscriptions-by-app-service-id](#get-attached-app-subscriptions-by-app-service-id) | Get Attached Subscriptions for Service |
| [search-app-services](#search-app-services) | Search Services |
| [search-attached-app-subscriptions-by-app-service-id](#search-attached-app-subscriptions-by-app-service-id) | Search Attached Subscriptions |
| [update-app-service-by-uuid](#update-app-service-by-uuid) | Update Service |

## create-app-service

Create Service

This API provides capability to create user's Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services create-app-service [flags]
```

**Options**

```
      --app-service-post-request-additional-properties string           app-service-post-request-additional-properties (JSON)
      --app-service-post-request-description string                     Customer-provided App Service description
      --app-service-post-request-endpoint string                        Accessible endpoint through this service
      --app-service-post-request-name string                            Customer-provided App Service name
      --app-service-post-request-project-additional-properties string   app-service-post-request-project-additional-properties (JSON)
      --app-service-post-request-project-project-id string              Subscriber-assigned project ID
      --app-service-post-request-source-domains string                  List of source domains from where traffic is allowed (JSON array)
      --app-service-post-request-type string                            app-service-post-request-type
      --request string                                                  JSON payload for additional optional fields not exposed as flags
```

## delete-app-service-by-uuid

Delete Service

This API provides capability to delete user's Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services delete-app-service-by-uuid [flags]
```

**Options**

```
      --app-service-id string   App Service UUID (required)
      --request string          JSON payload for request body fields
```

## get-app-service-by-uuid

Get Service

This API provides capability to retrieve user's Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services get-app-service-by-uuid [flags]
```

**Options**

```
      --app-service-id string   App Service UUID (required)
      --request string          JSON payload for request body fields
```

## get-attached-app-links-by-app-service-id

Get Attached Links for Service

This API provides capability to retrieve App Links attached to an App Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services get-attached-app-links-by-app-service-id [flags]
```

**Options**

```
      --app-service-id string   App Service UUID (required)
      --limit int               limit field
      --offset int              offset field
      --order string            order field
      --request string          JSON payload for additional optional fields not exposed as flags
      --state string            state field (JSON or string)
      --style string            style field
```

## get-attached-app-subscriptions-by-app-service-id

Get Attached Subscriptions for Service

This API provides capability to retrieve App Subscriptions attached to an App Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services get-attached-app-subscriptions-by-app-service-id [flags]
```

**Options**

```
      --app-service-id string   App Service UUID (required)
      --limit int               limit field
      --offset int              offset field
      --order string            order field
      --request string          JSON payload for additional optional fields not exposed as flags
      --state string            state field (JSON or string)
      --style string            style field
```

## search-app-services

Search Services

The API provides capability to get list of user's App Services using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services search-app-services [flags]
```

**Options**

```
      --app-service-search-request-additional-properties string              app-service-search-request-additional-properties (JSON)
      --app-service-search-request-filter-additional-properties string       app-service-search-request-filter-additional-properties (JSON)
      --app-service-search-request-filter-and string                         app-service-search-request-filter-and (JSON array)
      --app-service-search-request-pagination-additional-properties string   app-service-search-request-pagination-additional-properties (JSON)
      --app-service-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-service-search-request-pagination-offset int                     Index of the first element.
      --app-service-search-request-sort string                               app-service-search-request-sort (JSON array)
      --request string                                                       JSON payload for additional optional fields not exposed as flags
```

## search-attached-app-subscriptions-by-app-service-id

Search Attached Subscriptions

The API provides capability to get list of App Subscriptions attached to an App Service using search criteria

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services search-attached-app-subscriptions-by-app-service-id [flags]
```

**Options**

```
      --app-service-attached-app-subscription-search-request-additional-properties string              app-service-attached-app-subscription-search-request-additional-properties (JSON)
      --app-service-attached-app-subscription-search-request-filter-additional-properties string       app-service-attached-app-subscription-search-request-filter-additional-properties (JSON)
      --app-service-attached-app-subscription-search-request-filter-and string                         app-service-attached-app-subscription-search-request-filter-and (JSON array)
      --app-service-attached-app-subscription-search-request-pagination-additional-properties string   app-service-attached-app-subscription-search-request-pagination-additional-properties (JSON)
      --app-service-attached-app-subscription-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-service-attached-app-subscription-search-request-pagination-offset int                     Index of the first element.
      --app-service-attached-app-subscription-search-request-sort string                               app-service-attached-app-subscription-search-request-sort (JSON array)
      --app-service-id string                                                                          App Service UUID (required)
      --request string                                                                                 JSON payload for additional optional fields not exposed as flags
```

## update-app-service-by-uuid

Update Service

This API provides capability to update user's Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-services update-app-service-by-uuid [flags]
```

**Options**

```
      --app-service-change-operation string   app-service-change-operation field (JSON or string)
      --app-service-id string                 App Service UUID (required)
      --request string                        JSON payload for additional optional fields not exposed as flags
```
