## equinix networkedge availability-and-metros post-public-key

Create Public Key

### Synopsis

Creates a public key. If you are a reseller, pass the account number of your customer to create a key-name and key-value pair.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros post-public-key [flags]
```

### Options

```
  -h, --help[=true|false]                                 help for post-public-key
      --public-key-request-additional-properties string   public-key-request-additional-properties (JSON)
      --public-key-request-key-name string                Key name
      --public-key-request-key-type string                public-key-request-key-type
      --public-key-request-key-value string               Key value
      --request string                                    JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

