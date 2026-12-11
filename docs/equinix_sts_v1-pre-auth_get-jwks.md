## equinix sts v1-pre-auth get-jwks

Get JSON Web Key Set

### Synopsis

Returns the JSON Web Key Set used to verify tokens issued by this service.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-pre-auth get-jwks [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-jwks
      --request string      JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix sts v1-pre-auth](equinix_sts_v1-pre-auth.md)	 - Manage v1-pre-auth resources

