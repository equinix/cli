# equinix fabric application-subscriptions

Manage application-subscriptions resources

Commands for managing application-subscriptions resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-app-subscription](#create-app-subscription) | Create Subscription |
| [delete-app-subscription-by-uuid](#delete-app-subscription-by-uuid) | Delete Subscription |
| [get-app-subscription-by-uuid](#get-app-subscription-by-uuid) | Get Subscription |
| [search-app-subscriptions](#search-app-subscriptions) | Search Subscriptions |
| [update-app-subscription-by-uuid](#update-app-subscription-by-uuid) | Update Subscription |

## create-app-subscription

Create Subscription

This API provides capability to create user's Subscription

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-subscriptions create-app-subscription [flags]
```

**Options**

```
      --app-subscription-post-request-additional-properties string           app-subscription-post-request-additional-properties (JSON)
      --app-subscription-post-request-project-additional-properties string   app-subscription-post-request-project-additional-properties (JSON)
      --app-subscription-post-request-project-project-id string              Subscriber-assigned project ID
      --app-subscription-post-request-source-additional-properties string    app-subscription-post-request-source-additional-properties (JSON)
      --app-subscription-post-request-source-app-link string                 app-subscription-post-request-source-app-link (JSON)
      --app-subscription-post-request-source-ip-subnets string               List of IP subnets in CIDR notation (JSON array)
      --app-subscription-post-request-target-additional-properties string    app-subscription-post-request-target-additional-properties (JSON)
      --app-subscription-post-request-target-app-service string              app-subscription-post-request-target-app-service (JSON)
      --app-subscription-post-request-target-geo-scope string                Geo scope
      --app-subscription-post-request-target-prioritization string           app-subscription-post-request-target-prioritization
      --app-subscription-post-request-type string                            app-subscription-post-request-type
      --request string                                                       JSON payload for additional optional fields not exposed as flags
```

## delete-app-subscription-by-uuid

Delete Subscription

This API provides capability to delete user's Subscription

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-subscriptions delete-app-subscription-by-uuid [flags]
```

**Options**

```
      --app-subscription-id string   App Subscription UUID (required)
      --request string               JSON payload for request body fields
```

## get-app-subscription-by-uuid

Get Subscription

This API provides capability to retrieve user's Subscription

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-subscriptions get-app-subscription-by-uuid [flags]
```

**Options**

```
      --app-subscription-id string   App Subscription UUID (required)
      --request string               JSON payload for request body fields
```

## search-app-subscriptions

Search Subscriptions

The API provides capability to get list of user's App Subscriptions using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-subscriptions search-app-subscriptions [flags]
```

**Options**

```
      --app-subscription-search-request-additional-properties string              app-subscription-search-request-additional-properties (JSON)
      --app-subscription-search-request-filter-additional-properties string       app-subscription-search-request-filter-additional-properties (JSON)
      --app-subscription-search-request-filter-and string                         app-subscription-search-request-filter-and (JSON array)
      --app-subscription-search-request-pagination-additional-properties string   app-subscription-search-request-pagination-additional-properties (JSON)
      --app-subscription-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --app-subscription-search-request-pagination-offset int                     Index of the first element.
      --app-subscription-search-request-sort string                               app-subscription-search-request-sort (JSON array)
      --request string                                                            JSON payload for additional optional fields not exposed as flags
```

## update-app-subscription-by-uuid

Update Subscription

This API provides capability to update user's Subscription

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-subscriptions update-app-subscription-by-uuid [flags]
```

**Options**

```
      --app-subscription-change-operation string   app-subscription-change-operation field (JSON or string)
      --app-subscription-id string                 App Subscription UUID (required)
      --request string                             JSON payload for additional optional fields not exposed as flags
```
