## equinix fabric events search-last-op-events

Search last Operational Cloud Events

### Synopsis

This API provides capability to search last operational cloud events from a filtered query

Use --request flag to provide optional JSON payload fields.

```
equinix fabric events search-last-op-events [flags]
```

### Options

```
  -h, --help[=true|false]                                                   help for search-last-op-events
      --live-event-search-request-additional-properties string              live-event-search-request-additional-properties (JSON)
      --live-event-search-request-filter-additional-properties string       live-event-search-request-filter-additional-properties (JSON)
      --live-event-search-request-filter-and string                         live-event-search-request-filter-and (JSON array)
      --live-event-search-request-pagination-additional-properties string   live-event-search-request-pagination-additional-properties (JSON)
      --live-event-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --live-event-search-request-pagination-offset int                     Index of the first element.
      --request string                                                      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric events](equinix_fabric_events.md)	 - Manage events resources

