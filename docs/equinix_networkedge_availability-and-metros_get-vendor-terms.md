## equinix networkedge availability-and-metros get-vendor-terms

Get Vendor Terms

### Synopsis

Returns a link to a vendor's terms. The term "vendor" refers to the vendor of a virtual device on the Network Edge platform.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-vendor-terms [flags]
```

### Options

```
  -h, --help[=true|false]       help for get-vendor-terms
      --license-type string     license-type field
      --request string          JSON payload for additional optional fields not exposed as flags
      --vendor-package string   vendor-package field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

