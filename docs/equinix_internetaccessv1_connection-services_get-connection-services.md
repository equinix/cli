## equinix internetaccessv1 connection-services get-connection-services

Get list of available connection services

### Synopsis

# Only Connection Services available for EIA should be returned

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 connection-services get-connection-services [flags]
```

### Options

```
  -h, --help[=true|false]                                  help for get-connection-services
      --limit int                                          limit field
      --media-types-connector-types-locations-ibx string   media-types-connector-types-locations-ibx field
      --offset int                                         offset field
      --request string                                     JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv1 connection-services](equinix_internetaccessv1_connection-services.md)	 - Manage connection-services resources

