## equinix fabric precision-time-services delete-time-service-by-id

Delete Time Service by ID

### Synopsis

The API provides capability to delete Precision Time Service by service id

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services delete-time-service-by-id [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete-time-service-by-id
      --request string      JSON payload for request body fields
      --service-id string   Service UUID (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric precision-time-services](equinix_fabric_precision-time-services.md)	 - Manage precision-time-services resources

