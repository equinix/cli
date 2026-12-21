# equinix fabric route-aggregation-rules

Manage route-aggregation-rules resources

Commands for managing route-aggregation-rules resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-route-aggregation-rule](#create-route-aggregation-rule) | Create Route Aggregation Rule |
| [create-route-aggregation-rules-in-bulk](#create-route-aggregation-rules-in-bulk) | Bulk Create Route Aggregation Rules |
| [delete-route-aggregation-rule-by-uuid](#delete-route-aggregation-rule-by-uuid) | Delete Route Aggregation Rule |
| [get-route-aggregation-rule-by-uuid](#get-route-aggregation-rule-by-uuid) | Get Route Aggregation Rule by ID |
| [get-route-aggregation-rule-change-by-uuid](#get-route-aggregation-rule-change-by-uuid) | Get Change By ID |
| [get-route-aggregation-rule-changes](#get-route-aggregation-rule-changes) | Get Route Aggregation Rule Changes |
| [get-route-aggregation-rules](#get-route-aggregation-rules) | Get Route Aggregation Rules |
| [patch-route-aggregation-rule-by-uuid](#patch-route-aggregation-rule-by-uuid) | Update Route Aggregation Rule |
| [replace-route-aggregation-rule-by-uuid](#replace-route-aggregation-rule-by-uuid) | Replace Route Aggregation Rule |
| [search-route-aggregation-rules](#search-route-aggregation-rules) | Search Route Aggregation Rules |

## create-route-aggregation-rule

Create Route Aggregation Rule

This API provides capability to create a Route Aggregation Rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules create-route-aggregation-rule [flags]
```

**Options**

```
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                                 Route Aggregations Id (required)
      --route-aggregation-rules-base-additional-properties string   route-aggregation-rules-base-additional-properties (JSON)
      --route-aggregation-rules-base-description string             Customer-provided Route Aggregation Rule description
      --route-aggregation-rules-base-name string                    route-aggregation-rules-base-name
      --route-aggregation-rules-base-prefix string                  route-aggregation-rules-base-prefix
```

## create-route-aggregation-rules-in-bulk

Bulk Create Route Aggregation Rules

This API provides capability to create bulk route aggregation rules

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules create-route-aggregation-rules-in-bulk [flags]
```

**Options**

```
      --request string                                                      JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                                         Route Aggregations Id (required)
      --route-aggregation-rules-post-request-additional-properties string   route-aggregation-rules-post-request-additional-properties (JSON)
      --route-aggregation-rules-post-request-data string                    Route Aggregation Rule configuration (JSON array)
```

## delete-route-aggregation-rule-by-uuid

Delete Route Aggregation Rule

This API provides capability to delete a Route aggregation Rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules delete-route-aggregation-rule-by-uuid [flags]
```

**Options**

```
      --request string                     JSON payload for request body fields
      --route-aggregation-id string        Route Aggregations Id (required)
      --route-aggregation-rule-id string   Route Aggregation Rules Id (required)
```

## get-route-aggregation-rule-by-uuid

Get Route Aggregation Rule by ID

This API provides capability to view a Route Aggregation Rule by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules get-route-aggregation-rule-by-uuid [flags]
```

**Options**

```
      --request string                     JSON payload for request body fields
      --route-aggregation-id string        Route Aggregations Id (required)
      --route-aggregation-rule-id string   Route Aggregation Rules Id (required)
```

## get-route-aggregation-rule-change-by-uuid

Get Change By ID

This API provides capability to retrieve a specific Route Aggregation Rule's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules get-route-aggregation-rule-change-by-uuid [flags]
```

**Options**

```
      --change-id string                   Route Aggregation Rule Change UUID (required)
      --request string                     JSON payload for request body fields
      --route-aggregation-id string        Route Aggregations Id (required)
      --route-aggregation-rule-id string   Route Aggregation Rules Id (required)
```

## get-route-aggregation-rule-changes

Get Route Aggregation Rule Changes

This API provides capability to retrieve all of a Route Aggregation Rule's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules get-route-aggregation-rule-changes [flags]
```

**Options**

```
      --limit int                          limit field
      --offset int                         offset field
      --request string                     JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string        Route Aggregations Id (required)
      --route-aggregation-rule-id string   Route Aggregation Rules Id (required)
```

## get-route-aggregation-rules

Get Route Aggregation Rules

This API provides capability to get all Route Aggregations Rules for Fabric

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules get-route-aggregation-rules [flags]
```

**Options**

```
      --limit int                     limit field
      --offset int                    offset field
      --request string                JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string   Route Aggregations Id (required)
```

## patch-route-aggregation-rule-by-uuid

Update Route Aggregation Rule

This API provides capability to partially update a Route Aggregation Rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules patch-route-aggregation-rule-by-uuid [flags]
```

**Options**

```
      --request string                                      JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                         Route Aggregations Id (required)
      --route-aggregation-rule-id string                    Route Aggregation Rules Id (required)
      --route-aggregation-rules-patch-request-item string   route-aggregation-rules-patch-request-item field (JSON or string)
```

## replace-route-aggregation-rule-by-uuid

Replace Route Aggregation Rule

This API provides capability to replace a Route Aggregation Rule completely

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules replace-route-aggregation-rule-by-uuid [flags]
```

**Options**

```
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                                 Route Aggregations Id (required)
      --route-aggregation-rule-id string                            Route Aggregation Rules Id (required)
      --route-aggregation-rules-base-additional-properties string   route-aggregation-rules-base-additional-properties (JSON)
      --route-aggregation-rules-base-description string             Customer-provided Route Aggregation Rule description
      --route-aggregation-rules-base-name string                    route-aggregation-rules-base-name
      --route-aggregation-rules-base-prefix string                  route-aggregation-rules-base-prefix
```

## search-route-aggregation-rules

Search Route Aggregation Rules

This API provides capability to search Route Aggregation Rules

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules search-route-aggregation-rules [flags]
```

**Options**

```
      --request string                                                                               JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                                                                  Route Aggregations Id (required)
      --route-aggregation-rules-search-request-additional-properties string                          route-aggregation-rules-search-request-additional-properties (JSON)
      --route-aggregation-rules-search-request-filter-route-aggregation-rule-and-expression string   route-aggregation-rules-search-request-filter-route-aggregation-rule-and-expression (JSON)
      --route-aggregation-rules-search-request-filter-route-aggregation-rule-or-expression string    route-aggregation-rules-search-request-filter-route-aggregation-rule-or-expression (JSON)
      --route-aggregation-rules-search-request-pagination-additional-properties string               route-aggregation-rules-search-request-pagination-additional-properties (JSON)
      --route-aggregation-rules-search-request-pagination-limit int                                  Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --route-aggregation-rules-search-request-pagination-offset int                                 Index of the first element.
      --route-aggregation-rules-search-request-sort string                                           route-aggregation-rules-search-request-sort (JSON array)
```
