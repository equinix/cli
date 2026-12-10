## equinix internetaccessv1 cabinets get-cabinets

Get list of available Cabinets

### Synopsis

# Only Cabinets available for EIA should be returned

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 cabinets get-cabinets [flags]
```

### Options

```
      --account-account-number string   account-account-number field
      --cage-space-id string            cage-space-id field
  -h, --help[=true|false]               help for get-cabinets
      --limit int                       limit field
      --location-ibx string             location-ibx field
      --offset int                      offset field
      --request string                  JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv1 cabinets](equinix_internetaccessv1_cabinets.md)	 - Manage cabinets resources

