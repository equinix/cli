## equinix diloa loa search

Retrieve Digital LOA Documents

### Synopsis

Returns Digital LOA documents that match the specified criteria.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa search [flags]
```

### Options

```
  -h, --help[=true|false]                                help for search
      --limit int                                        limit field
      --loa-search-additional-properties string          loa-search-additional-properties (JSON)
      --loa-search-filter-additional-properties string   loa-search-filter-additional-properties (JSON)
      --loa-search-filter-and string                     Search criterion list (JSON array)
      --offset int                                       offset field
      --request string                                   JSON payload for additional optional fields not exposed as flags
      --sort string                                      sort field (JSON or string)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix diloa loa](equinix_diloa_loa.md)	 - Manage loa resources

