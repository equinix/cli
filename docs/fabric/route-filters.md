# equinix fabric route-filters

Manage route-filters resources

Commands for managing route-filters resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [attach-connection-route-filter](#attach-connection-route-filter) | Attach Route Filter |
| [create-route-filter](#create-route-filter) | Create Route Filter |
| [delete-route-filter-by-uuid](#delete-route-filter-by-uuid) | Delete Route Filter |
| [detach-connection-route-filter](#detach-connection-route-filter) | Detach Route Filter |
| [get-connection-route-filter-by-uuid](#get-connection-route-filter-by-uuid) | Get Route Filter |
| [get-connection-route-filters](#get-connection-route-filters) | Get Connection Route Filters |
| [get-route-filter-by-uuid](#get-route-filter-by-uuid) | Get Route Filter by ID |
| [get-route-filter-change-by-uuid](#get-route-filter-change-by-uuid) | Get Change By ID |
| [get-route-filter-changes](#get-route-filter-changes) | Get Route Filter Changes |
| [get-route-filter-connections](#get-route-filter-connections) | Get All Connections on Route Filter |
| [patch-route-filter-by-uuid](#patch-route-filter-by-uuid) | Update Route Filter |
| [search-cloud-router-route-filter-attachments](#search-cloud-router-route-filter-attachments) | Search Cloud Router Route Filter Attachments |
| [search-route-filters](#search-route-filters) | Search Route Filters |

## attach-connection-route-filter

Attach Route Filter

This API provides capability to attach a Route Filter to a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters attach-connection-route-filter [flags]
```

**Options**

```
      --connection-id string                                         Connection Id (required)
      --connection-route-filters-base-additional-properties string   connection-route-filters-base-additional-properties (JSON)
      --connection-route-filters-base-direction string               connection-route-filters-base-direction
      --request string                                               JSON payload for additional optional fields not exposed as flags
      --route-filter-id string                                       Route Filters Id (required)
```

## create-route-filter

Create Route Filter

This API provides capability to create a Route Filter

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters create-route-filter [flags]
```

**Options**

```
      --request string                                            JSON payload for additional optional fields not exposed as flags
      --route-filters-base-additional-properties string           route-filters-base-additional-properties (JSON)
      --route-filters-base-description string                     Customer-provided connection description
      --route-filters-base-name string                            route-filters-base-name
      --route-filters-base-project-additional-properties string   route-filters-base-project-additional-properties (JSON)
      --route-filters-base-project-project-id string              Subscriber-assigned project ID
      --route-filters-base-type string                            route-filters-base-type
```

## delete-route-filter-by-uuid

Delete Route Filter

This API provides capability to delete a Route Filter

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters delete-route-filter-by-uuid [flags]
```

**Options**

```
      --request string           JSON payload for request body fields
      --route-filter-id string   Route Filters Id (required)
```

## detach-connection-route-filter

Detach Route Filter

This API provides capability to detach a Route Filter from a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters detach-connection-route-filter [flags]
```

**Options**

```
      --connection-id string     Connection Id (required)
      --request string           JSON payload for request body fields
      --route-filter-id string   Route Filters Id (required)
```

## get-connection-route-filter-by-uuid

Get Route Filter

This API provides capability to view a specific Route Filter attached to a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters get-connection-route-filter-by-uuid [flags]
```

**Options**

```
      --connection-id string     Connection Id (required)
      --request string           JSON payload for request body fields
      --route-filter-id string   Route Filters Id (required)
```

## get-connection-route-filters

Get Connection Route Filters

This API provides capability to view all Route Filters attached to a Connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters get-connection-route-filters [flags]
```

**Options**

```
      --connection-id string   Connection Id (required)
      --request string         JSON payload for request body fields
```

## get-route-filter-by-uuid

Get Route Filter by ID

This API provides capability to view a Route Filter by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters get-route-filter-by-uuid [flags]
```

**Options**

```
      --request string           JSON payload for request body fields
      --route-filter-id string   Route Filters Id (required)
```

## get-route-filter-change-by-uuid

Get Change By ID

This API provides capability to retrieve a specific Route Filter's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters get-route-filter-change-by-uuid [flags]
```

**Options**

```
      --change-id string         Routing Protocol Change UUID (required)
      --request string           JSON payload for request body fields
      --route-filter-id string   Route Filters Id (required)
```

## get-route-filter-changes

Get Route Filter Changes

This API provides capability to retrieve all of a Route Filter's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters get-route-filter-changes [flags]
```

**Options**

```
      --limit int                limit field
      --offset int               offset field
      --request string           JSON payload for additional optional fields not exposed as flags
      --route-filter-id string   Route Filters Id (required)
```

## get-route-filter-connections

Get All Connections on Route Filter

This API provides capability to view all Connections using the Route Filter

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters get-route-filter-connections [flags]
```

**Options**

```
      --request string           JSON payload for request body fields
      --route-filter-id string   Route Filters Id (required)
```

## patch-route-filter-by-uuid

Update Route Filter

This API provides capability to partially update a Route Filter

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters patch-route-filter-by-uuid [flags]
```

**Options**

```
      --request string                            JSON payload for additional optional fields not exposed as flags
      --route-filter-id string                    Route Filters Id (required)
      --route-filters-patch-request-item string   route-filters-patch-request-item field (JSON or string)
```

## search-cloud-router-route-filter-attachments

Search Cloud Router Route Filter Attachments

This API provides capability to search route filter attachments for a given cloud router (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters search-cloud-router-route-filter-attachments [flags]
```

**Options**

```
      --cloud-router-route-filters-search-base-additional-properties string                             cloud-router-route-filters-search-base-additional-properties (JSON)
      --cloud-router-route-filters-search-base-filter-cloud-router-route-filter-and-expression string   cloud-router-route-filters-search-base-filter-cloud-router-route-filter-and-expression (JSON)
      --cloud-router-route-filters-search-base-filter-cloud-router-route-filter-or-expression string    cloud-router-route-filters-search-base-filter-cloud-router-route-filter-or-expression (JSON)
      --cloud-router-route-filters-search-base-pagination-additional-properties string                  cloud-router-route-filters-search-base-pagination-additional-properties (JSON)
      --cloud-router-route-filters-search-base-pagination-limit int                                     Maximum number of search results returned per page. Number must be between 1 and 100, and the default is 20.
      --cloud-router-route-filters-search-base-pagination-next string                                   URL relative to the next item in the response.
      --cloud-router-route-filters-search-base-pagination-offset int                                    Index of the first item returned in the response. The default is 0.
      --cloud-router-route-filters-search-base-pagination-previous string                               URL relative to the previous item in the response.
      --cloud-router-route-filters-search-base-pagination-total int                                     Total number of elements returned.
      --cloud-router-route-filters-search-base-sort string                                              cloud-router-route-filters-search-base-sort (JSON array)
      --request string                                                                                  JSON payload for additional optional fields not exposed as flags
      --router-id string                                                                                Cloud Router UUID (required)
```

## search-route-filters

Search Route Filters

This API provides capability to search Route Filters

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filters search-route-filters [flags]
```

**Options**

```
      --request string                                                         JSON payload for additional optional fields not exposed as flags
      --route-filters-search-request-additional-properties string              route-filters-search-request-additional-properties (JSON)
      --route-filters-search-request-filter-search-and-expression string       route-filters-search-request-filter-search-and-expression (JSON)
      --route-filters-search-request-filter-search-or-expression string        route-filters-search-request-filter-search-or-expression (JSON)
      --route-filters-search-request-pagination-additional-properties string   route-filters-search-request-pagination-additional-properties (JSON)
      --route-filters-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --route-filters-search-request-pagination-offset int                     Index of the first element.
      --route-filters-search-request-sort string                               route-filters-search-request-sort (JSON array)
```
