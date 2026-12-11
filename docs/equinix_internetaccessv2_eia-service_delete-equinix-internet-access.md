## equinix internetaccessv2 eia-service delete-equinix-internet-access

Deletes Equinix Internet Access Service

### Synopsis

Delete Equinix Internet Access product by passing the id of the service. The entire request either succeeds or fails. <font color="red"><sup color="red">Beta</sup></font>

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv2 eia-service delete-equinix-internet-access [flags]
```

### Options

```
      --dry-run[=true|false]   dry-run field
  -h, --help[=true|false]      help for delete-equinix-internet-access
      --request string         JSON payload for additional optional fields not exposed as flags
      --service-id string      Service identifier (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv2 eia-service](equinix_internetaccessv2_eia-service.md)	 - Manage eia-service resources

