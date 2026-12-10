## equinix fabric service-tokens delete-service-token-by-uuid

Delete Service Token by ID

### Synopsis

Delete Service Tokens removes an Equinix Fabric service token corresponding to the specified uuid which are in INACTIVE state

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-tokens delete-service-token-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]         help for delete-service-token-by-uuid
      --request string            JSON payload for request body fields
      --service-token-id string   Service Token UUID (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric service-tokens](equinix_fabric_service-tokens.md)	 - Manage service-tokens resources

