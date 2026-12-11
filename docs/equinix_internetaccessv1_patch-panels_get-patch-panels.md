## equinix internetaccessv1 patch-panels get-patch-panels

Get list of available Patch Panels

### Synopsis

# Only Cages available for EIA should be returned

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 patch-panels get-patch-panels [flags]
```

### Options

```
      --account-account-number string   account-account-number field
      --cabinet-space-id string         cabinet-space-id field
      --cage-space-id string            cage-space-id field
  -h, --help[=true|false]               help for get-patch-panels
      --limit int                       limit field
      --location-ibx string             location-ibx field
      --media-types-name string         media-types-name field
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

* [equinix internetaccessv1 patch-panels](equinix_internetaccessv1_patch-panels.md)	 - Manage patch-panels resources

