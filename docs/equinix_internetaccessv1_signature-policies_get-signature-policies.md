## equinix internetaccessv1 signature-policies get-signature-policies

List signature policies

### Synopsis

# Returns list of signature policies as JSON object list

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 signature-policies get-signature-policies [flags]
```

### Options

```
  -h, --help[=true|false]              help for get-signature-policies
      --limit int                      limit field
      --location-country-code string   location-country-code field
      --offset int                     offset field
      --request string                 JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv1 signature-policies](equinix_internetaccessv1_signature-policies.md)	 - Manage signature-policies resources

