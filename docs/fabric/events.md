# equinix fabric events

Manage events resources

Commands for managing events resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-cloud-event](#get-cloud-event) | Get Cloud Event |
| [get-cloud-event-by-asset-id](#get-cloud-event-by-asset-id) | Get Cloud Events by Asset Id (Deprecated) |
| [search-cloud-events](#search-cloud-events) | Search Cloud Events |
| [search-last-op-events](#search-last-op-events) | Search last Operational Cloud Events |

## get-cloud-event

Get Cloud Event

This API provides capability to retrieve a cloud event by uuid

Use --request flag to provide optional JSON payload fields.

```
equinix fabric events get-cloud-event [flags]
```

**Options**

```
      --cloud-event-id string   Cloud Event UUID (required)
      --request string          JSON payload for request body fields
```

## get-cloud-event-by-asset-id

Get Cloud Events by Asset Id (Deprecated)

This API provides capability to retrieve cloud events of an asset id Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix fabric events get-cloud-event-by-asset-id [flags]
```

**Options**

```
      --asset string      asset (required)
      --asset-id string   asset UUID (required)
      --limit int         limit field
      --offset int        offset field
      --request string    JSON payload for additional optional fields not exposed as flags
```

## search-cloud-events

Search Cloud Events

This API provides capability to search cloud events from a filtered query

Use --request flag to provide optional JSON payload fields.

```
equinix fabric events search-cloud-events [flags]
```

**Options**

```
      --cloud-event-search-request-additional-properties string              cloud-event-search-request-additional-properties (JSON)
      --cloud-event-search-request-filter-additional-properties string       cloud-event-search-request-filter-additional-properties (JSON)
      --cloud-event-search-request-filter-and string                         cloud-event-search-request-filter-and (JSON array)
      --cloud-event-search-request-pagination-additional-properties string   cloud-event-search-request-pagination-additional-properties (JSON)
      --cloud-event-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cloud-event-search-request-pagination-offset int                     Index of the first element.
      --request string                                                       JSON payload for additional optional fields not exposed as flags
```

## search-last-op-events

Search last Operational Cloud Events

This API provides capability to search last operational cloud events from a filtered query

Use --request flag to provide optional JSON payload fields.

```
equinix fabric events search-last-op-events [flags]
```

**Options**

```
      --live-event-search-request-additional-properties string              live-event-search-request-additional-properties (JSON)
      --live-event-search-request-filter-additional-properties string       live-event-search-request-filter-additional-properties (JSON)
      --live-event-search-request-filter-and string                         live-event-search-request-filter-and (JSON array)
      --live-event-search-request-pagination-additional-properties string   live-event-search-request-pagination-additional-properties (JSON)
      --live-event-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --live-event-search-request-pagination-offset int                     Index of the first element.
      --request string                                                      JSON payload for additional optional fields not exposed as flags
```
