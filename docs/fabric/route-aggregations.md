# equinix fabric route-aggregations

Manage route-aggregations resources

Commands for managing route-aggregations resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [attach-connection-route-aggregation](#attach-connection-route-aggregation) | Attach Aggregation |
| [create-route-aggregation](#create-route-aggregation) | Create Route Aggregation |
| [delete-route-aggregation-by-uuid](#delete-route-aggregation-by-uuid) | Delete Aggregation |
| [detach-connection-route-aggregation](#detach-connection-route-aggregation) | Detach Aggregation |
| [get-connection-route-aggregation-by-uuid](#get-connection-route-aggregation-by-uuid) | Get Aggregation |
| [get-connection-route-aggregations](#get-connection-route-aggregations) | Get Connection Route Aggregations |
| [get-route-aggregation-by-uuid](#get-route-aggregation-by-uuid) | Get Aggregation |
| [get-route-aggregation-change-by-uuid](#get-route-aggregation-change-by-uuid) | Get Change By ID |
| [get-route-aggregation-changes](#get-route-aggregation-changes) | Get Route Aggregation Changes |
| [get-route-aggregation-connections](#get-route-aggregation-connections) | Get Route Aggregation Connections |
| [patch-route-aggregation-by-uuid](#patch-route-aggregation-by-uuid) | Update Route Aggregation |
| [search-cloud-router-route-aggregation-attachments](#search-cloud-router-route-aggregation-attachments) | Search Cloud Router Route Aggregation Attachments |
| [search-route-aggregations](#search-route-aggregations) | Search Route Aggregations |

## attach-connection-route-aggregation

Attach Aggregation

This API provides capability to attach a Route Aggregation to a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations attach-connection-route-aggregation [flags]
```

**Options**

```
      --connection-id string          Connection Id (required)
      --request string                JSON payload for request body fields
      --route-aggregation-id string   Route Aggregations Id (required)
```

## create-route-aggregation

Create Route Aggregation

This API provides capability to create a Route Aggregation

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations create-route-aggregation [flags]
```

**Options**

```
      --request string                                                 JSON payload for additional optional fields not exposed as flags
      --route-aggregations-base-additional-properties string           route-aggregations-base-additional-properties (JSON)
      --route-aggregations-base-description string                     Customer-provided connection description
      --route-aggregations-base-name string                            route-aggregations-base-name
      --route-aggregations-base-project-additional-properties string   route-aggregations-base-project-additional-properties (JSON)
      --route-aggregations-base-project-project-id string              Subscriber-assigned project ID
      --route-aggregations-base-type string                            route-aggregations-base-type
```

## delete-route-aggregation-by-uuid

Delete Aggregation

This API provides capability to delete a Route Aggregation

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations delete-route-aggregation-by-uuid [flags]
```

**Options**

```
      --request string                JSON payload for request body fields
      --route-aggregation-id string   Route Aggregations Id (required)
```

## detach-connection-route-aggregation

Detach Aggregation

This API provides capability to detach a Route Aggregation from a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations detach-connection-route-aggregation [flags]
```

**Options**

```
      --connection-id string          Connection Id (required)
      --request string                JSON payload for request body fields
      --route-aggregation-id string   Route Aggregations Id (required)
```

## get-connection-route-aggregation-by-uuid

Get Aggregation

This API provides capability to view a specific Route Aggregation attached to a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations get-connection-route-aggregation-by-uuid [flags]
```

**Options**

```
      --connection-id string          Connection Id (required)
      --request string                JSON payload for request body fields
      --route-aggregation-id string   Route Aggregations Id (required)
```

## get-connection-route-aggregations

Get Connection Route Aggregations

This API provides capability to view all Route Aggregations attached to a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations get-connection-route-aggregations [flags]
```

**Options**

```
      --connection-id string   Connection Id (required)
      --request string         JSON payload for request body fields
```

## get-route-aggregation-by-uuid

Get Aggregation

This API provides capability to view a Route Aggregation by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations get-route-aggregation-by-uuid [flags]
```

**Options**

```
      --request string                JSON payload for request body fields
      --route-aggregation-id string   Route Aggregations Id (required)
```

## get-route-aggregation-change-by-uuid

Get Change By ID

This API provides capability to retrieve a specific Route Aggregation's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations get-route-aggregation-change-by-uuid [flags]
```

**Options**

```
      --change-id string              Routing Protocol Change UUID (required)
      --request string                JSON payload for request body fields
      --route-aggregation-id string   Route Aggregations Id (required)
```

## get-route-aggregation-changes

Get Route Aggregation Changes

This API provides capability to retrieve all of a Route Aggregation's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations get-route-aggregation-changes [flags]
```

**Options**

```
      --limit int                     limit field
      --offset int                    offset field
      --request string                JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string   Route Aggregations Id (required)
```

## get-route-aggregation-connections

Get Route Aggregation Connections

This API provides capability to view all Connections using the Route Aggregation

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations get-route-aggregation-connections [flags]
```

**Options**

```
      --request string                JSON payload for request body fields
      --route-aggregation-id string   Route Aggregations Id (required)
```

## patch-route-aggregation-by-uuid

Update Route Aggregation

This API provides capability to partially update a Route Aggregation

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations patch-route-aggregation-by-uuid [flags]
```

**Options**

```
      --request string                                 JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                    Route Aggregations Id (required)
      --route-aggregations-patch-request-item string   route-aggregations-patch-request-item field (JSON or string)
```

## search-cloud-router-route-aggregation-attachments

Search Cloud Router Route Aggregation Attachments

This API provides capability to search route aggregation attachments for a given cloud router (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations search-cloud-router-route-aggregation-attachments [flags]
```

**Options**

```
      --cloud-router-route-aggregations-search-base-additional-properties string                                  cloud-router-route-aggregations-search-base-additional-properties (JSON)
      --cloud-router-route-aggregations-search-base-filter-cloud-router-route-aggregation-and-expression string   cloud-router-route-aggregations-search-base-filter-cloud-router-route-aggregation-and-expression (JSON)
      --cloud-router-route-aggregations-search-base-filter-cloud-router-route-aggregation-or-expression string    cloud-router-route-aggregations-search-base-filter-cloud-router-route-aggregation-or-expression (JSON)
      --cloud-router-route-aggregations-search-base-pagination-additional-properties string                       cloud-router-route-aggregations-search-base-pagination-additional-properties (JSON)
      --cloud-router-route-aggregations-search-base-pagination-limit int                                          Maximum number of search results returned per page. Number must be between 1 and 100, and the default is 20.
      --cloud-router-route-aggregations-search-base-pagination-next string                                        URL relative to the next item in the response.
      --cloud-router-route-aggregations-search-base-pagination-offset int                                         Index of the first item returned in the response. The default is 0.
      --cloud-router-route-aggregations-search-base-pagination-previous string                                    URL relative to the previous item in the response.
      --cloud-router-route-aggregations-search-base-pagination-total int                                          Total number of elements returned.
      --cloud-router-route-aggregations-search-base-sort string                                                   cloud-router-route-aggregations-search-base-sort (JSON array)
      --request string                                                                                            JSON payload for additional optional fields not exposed as flags
      --router-id string                                                                                          Cloud Router UUID (required)
```

## search-route-aggregations

Search Route Aggregations

This API provides capability to search Route Aggregations

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations search-route-aggregations [flags]
```

**Options**

```
      --request string                                                              JSON payload for additional optional fields not exposed as flags
      --route-aggregations-search-request-additional-properties string              route-aggregations-search-request-additional-properties (JSON)
      --route-aggregations-search-request-filter-search-and-expression string       route-aggregations-search-request-filter-search-and-expression (JSON)
      --route-aggregations-search-request-filter-search-or-expression string        route-aggregations-search-request-filter-search-or-expression (JSON)
      --route-aggregations-search-request-pagination-additional-properties string   route-aggregations-search-request-pagination-additional-properties (JSON)
      --route-aggregations-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --route-aggregations-search-request-pagination-offset int                     Index of the first element.
      --route-aggregations-search-request-sort string                               route-aggregations-search-request-sort (JSON array)
```
