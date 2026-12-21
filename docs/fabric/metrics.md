# equinix fabric metrics

Manage metrics resources

Commands for managing metrics resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-metric-by-asset-id](#get-metric-by-asset-id) | Get Metrics by Asset Id (Deprecated) |
| [get-metric-by-name](#get-metric-by-name) | Get Metrics by Name |
| [search-metrics](#search-metrics) | Search Metrics |

## get-metric-by-asset-id

Get Metrics by Asset Id (Deprecated)

This API provides capability to retrieve Metrics of an asset id Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix fabric metrics get-metric-by-asset-id [flags]
```

**Options**

```
      --asset string      asset (required)
      --asset-id string   asset UUID (required)
      --limit int         limit field
      --name string       name field
      --offset int        offset field
      --request string    JSON payload for additional optional fields not exposed as flags
```

## get-metric-by-name

Get Metrics by Name

This API provides capability to retrieve Metrics by specific wildcard metric types

Use --request flag to provide optional JSON payload fields.

```
equinix fabric metrics get-metric-by-name [flags]
```

**Options**

```
      --limit int        limit field
      --name string      name field
      --offset int       offset field
      --request string   JSON payload for additional optional fields not exposed as flags
      --value string     value field
```

## search-metrics

Search Metrics

This API provides capability to search metrics from a filtered query

Use --request flag to provide optional JSON payload fields.

```
equinix fabric metrics search-metrics [flags]
```

**Options**

```
      --metrics-search-request-additional-properties string              metrics-search-request-additional-properties (JSON)
      --metrics-search-request-filter-additional-properties string       metrics-search-request-filter-additional-properties (JSON)
      --metrics-search-request-filter-and string                         metrics-search-request-filter-and (JSON array)
      --metrics-search-request-pagination-additional-properties string   metrics-search-request-pagination-additional-properties (JSON)
      --metrics-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --metrics-search-request-pagination-offset int                     Index of the first element.
      --request string                                                   JSON payload for additional optional fields not exposed as flags
```
