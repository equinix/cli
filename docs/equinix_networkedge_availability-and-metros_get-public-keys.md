## equinix networkedge availability-and-metros get-public-keys

Get Public Keys

### Synopsis

Returns the SSH public keys associated with this organization. If you are a reseller, please pass the account number of you customer to get the public keys.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-public-keys [flags]
```

### Options

```
      --account-ucm-id string   account-ucm-id field
  -h, --help[=true|false]       help for get-public-keys
      --project-ids string      project-ids field
      --request string          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

