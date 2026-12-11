## equinix fabric cross-connects get-cross-connect-notes-by-uuid

Get Cross Connect Notes

### Synopsis

The API provides capability to get the notes added to a Cross Connect by Cross Connect ID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects get-cross-connect-notes-by-uuid [flags]
```

### Options

```
      --cross-connect-id string   Cross Connect UUID. (required)
  -h, --help[=true|false]         help for get-cross-connect-notes-by-uuid
      --limit int                 limit field
      --offset int                offset field
      --request string            JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric cross-connects](equinix_fabric_cross-connects.md)	 - Manage cross-connects resources

