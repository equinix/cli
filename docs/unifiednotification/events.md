# equinix unifiednotification events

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
| [get-notifications](#get-notifications) | Search notification |

## get-notifications

Search notification

Search events by search criteria

Use --request flag to provide optional JSON payload fields.

```
equinix unifiednotification events get-notifications [flags]
```

**Options**

```
      --event-search-request-additional-properties string              event-search-request-additional-properties (JSON)
      --event-search-request-filter-account-number string              event-search-request-filter-account-number (JSON array)
      --event-search-request-filter-additional-properties string       event-search-request-filter-additional-properties (JSON)
      --event-search-request-filter-category string                    event-search-request-filter-category (JSON array)
      --event-search-request-filter-created-date-time string           event-search-request-filter-created-date-time (JSON array)
      --event-search-request-filter-notification-number string         event-search-request-filter-notification-number (JSON array)
      --event-search-request-filter-type string                        event-search-request-filter-type (JSON array)
      --event-search-request-pagination-additional-properties string   event-search-request-pagination-additional-properties (JSON)
      --event-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 25.
      --event-search-request-pagination-offset int                     Index of the first element.
      --event-search-request-sort string                               event-search-request-sort (JSON array)
      --request string                                                 JSON payload for additional optional fields not exposed as flags
```
