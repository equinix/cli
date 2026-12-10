## equinix fabric cross-connects search-cross-connects

Search Cross Connects

### Synopsis

The API provides capability to get list of user's Cross Connects using search criteria, including optional filtering, pagination and sorting.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects search-cross-connects [flags]
```

### Options

```
      --cross-connect-search-request-additional-properties string              cross-connect-search-request-additional-properties (JSON)
      --cross-connect-search-request-filter-additional-properties string       cross-connect-search-request-filter-additional-properties (JSON)
      --cross-connect-search-request-filter-and string                         cross-connect-search-request-filter-and (JSON array)
      --cross-connect-search-request-pagination-additional-properties string   cross-connect-search-request-pagination-additional-properties (JSON)
      --cross-connect-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cross-connect-search-request-pagination-offset int                     Index of the first element.
      --cross-connect-search-request-sort string                               cross-connect-search-request-sort (JSON array)
  -h, --help[=true|false]                                                      help for search-cross-connects
      --request string                                                         JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric cross-connects](equinix_fabric_cross-connects.md)	 - Manage cross-connects resources

