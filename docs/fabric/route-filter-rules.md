# equinix fabric route-filter-rules

Manage route-filter-rules resources

Commands for managing route-filter-rules resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-route-filter-rule](#create-route-filter-rule) | Create Route Filter Rule |
| [create-route-filter-rules-in-bulk](#create-route-filter-rules-in-bulk) | Bulk Create Route Filter Rules |
| [delete-route-filter-rule-by-uuid](#delete-route-filter-rule-by-uuid) | Delete Route Filter Rule |
| [get-route-filter-rule-by-uuid](#get-route-filter-rule-by-uuid) | Get Route Filter Rule by ID |
| [get-route-filter-rule-change-by-uuid](#get-route-filter-rule-change-by-uuid) | Get Change By ID |
| [get-route-filter-rule-changes](#get-route-filter-rule-changes) | Get Route Filter Rule Changes |
| [get-route-filter-rules](#get-route-filter-rules) | Get Route Filter Rules |
| [patch-route-filter-rule-by-uuid](#patch-route-filter-rule-by-uuid) | Update Route Filter Rule |
| [replace-route-filter-rule-by-uuid](#replace-route-filter-rule-by-uuid) | Replace Route Filter Rule |
| [search-route-filter-rules](#search-route-filter-rules) | Search Route Filter Rules |

## create-route-filter-rule

Create Route Filter Rule

This API provides capability to create a Route Filter Rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules create-route-filter-rule [flags]
```

**Options**

```
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --route-filter-id string                                 Route Filters Id (required)
      --route-filter-rules-base-additional-properties string   route-filter-rules-base-additional-properties (JSON)
      --route-filter-rules-base-description string             Customer-provided Route Filter Rule description
      --route-filter-rules-base-name string                    route-filter-rules-base-name
      --route-filter-rules-base-prefix string                  route-filter-rules-base-prefix
      --route-filter-rules-base-prefix-match string            route-filter-rules-base-prefix-match
```

## create-route-filter-rules-in-bulk

Bulk Create Route Filter Rules

This API provides capability to create bulk route filter rules

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules create-route-filter-rules-in-bulk [flags]
```

**Options**

```
      --request string                                                 JSON payload for additional optional fields not exposed as flags
      --route-filter-id string                                         Route Filters Id (required)
      --route-filter-rules-post-request-additional-properties string   route-filter-rules-post-request-additional-properties (JSON)
      --route-filter-rules-post-request-data string                    Route Filter Rule configuration (JSON array)
```

## delete-route-filter-rule-by-uuid

Delete Route Filter Rule

This API provides capability to delete a Route Filter Rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules delete-route-filter-rule-by-uuid [flags]
```

**Options**

```
      --request string                JSON payload for request body fields
      --route-filter-id string        Route Filters Id (required)
      --route-filter-rule-id string   Route  Filter  Rules Id (required)
```

## get-route-filter-rule-by-uuid

Get Route Filter Rule by ID

This API provides capability to view a Route Filter Rule by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules get-route-filter-rule-by-uuid [flags]
```

**Options**

```
      --request string                JSON payload for request body fields
      --route-filter-id string        Route Filters Id (required)
      --route-filter-rule-id string   Route  Filter  Rules Id (required)
```

## get-route-filter-rule-change-by-uuid

Get Change By ID

This API provides capability to retrieve a specific Route Filter Rule's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules get-route-filter-rule-change-by-uuid [flags]
```

**Options**

```
      --change-id string              Route Filter Rule Change UUID (required)
      --request string                JSON payload for request body fields
      --route-filter-id string        Route Filters Id (required)
      --route-filter-rule-id string   Route  Filter  Rules Id (required)
```

## get-route-filter-rule-changes

Get Route Filter Rule Changes

This API provides capability to retrieve all of a Route Filter Rule's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules get-route-filter-rule-changes [flags]
```

**Options**

```
      --limit int                     limit field
      --offset int                    offset field
      --request string                JSON payload for additional optional fields not exposed as flags
      --route-filter-id string        Route Filters Id (required)
      --route-filter-rule-id string   Route  Filter  Rules Id (required)
```

## get-route-filter-rules

Get Route Filter Rules

This API provides capability to get all Route Filters Rules for Fabric

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules get-route-filter-rules [flags]
```

**Options**

```
      --limit int                limit field
      --offset int               offset field
      --request string           JSON payload for additional optional fields not exposed as flags
      --route-filter-id string   Route Filters Id (required)
```

## patch-route-filter-rule-by-uuid

Update Route Filter Rule

This API provides capability to partially update a Route Filter Rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules patch-route-filter-rule-by-uuid [flags]
```

**Options**

```
      --request string                                 JSON payload for additional optional fields not exposed as flags
      --route-filter-id string                         Route Filters Id (required)
      --route-filter-rule-id string                    Route  Filter  Rules Id (required)
      --route-filter-rules-patch-request-item string   route-filter-rules-patch-request-item field (JSON or string)
```

## replace-route-filter-rule-by-uuid

Replace Route Filter Rule

This API provides capability to replace a Route Filter Rule completely

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules replace-route-filter-rule-by-uuid [flags]
```

**Options**

```
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --route-filter-id string                                 Route Filters Id (required)
      --route-filter-rule-id string                            Route  Filter  Rules Id (required)
      --route-filter-rules-base-additional-properties string   route-filter-rules-base-additional-properties (JSON)
      --route-filter-rules-base-description string             Customer-provided Route Filter Rule description
      --route-filter-rules-base-name string                    route-filter-rules-base-name
      --route-filter-rules-base-prefix string                  route-filter-rules-base-prefix
      --route-filter-rules-base-prefix-match string            route-filter-rules-base-prefix-match
```

## search-route-filter-rules

Search Route Filter Rules

This API provides capability to search Route Filter Rules

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules search-route-filter-rules [flags]
```

**Options**

```
      --request string                                                                     JSON payload for additional optional fields not exposed as flags
      --route-filter-id string                                                             Route Filters Id (required)
      --route-filter-rules-search-request-additional-properties string                     route-filter-rules-search-request-additional-properties (JSON)
      --route-filter-rules-search-request-filter-route-filter-rule-and-expression string   route-filter-rules-search-request-filter-route-filter-rule-and-expression (JSON)
      --route-filter-rules-search-request-filter-route-filter-rule-or-expression string    route-filter-rules-search-request-filter-route-filter-rule-or-expression (JSON)
      --route-filter-rules-search-request-pagination-additional-properties string          route-filter-rules-search-request-pagination-additional-properties (JSON)
      --route-filter-rules-search-request-pagination-limit int                             Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --route-filter-rules-search-request-pagination-offset int                            Index of the first element.
      --route-filter-rules-search-request-sort string                                      route-filter-rules-search-request-sort (JSON array)
```
