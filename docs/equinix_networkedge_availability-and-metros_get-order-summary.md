## equinix networkedge availability-and-metros get-order-summary

Get Order Summary

### Synopsis

Gets the order summary as a printable pdf file. This API helps customers who have to go through a PO process at their end to make a purchase and need a formal quote

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-order-summary [flags]
```

### Options

```
      --account-number int                   account-number field
      --account-ucm-id string                account-ucm-id field
      --additional-bandwidth int             additional-bandwidth field
      --core int                             core field
      --device-management-type string        device-management-type field
  -h, --help[=true|false]                    help for get-order-summary
      --license-type string                  license-type field
      --metro string                         metro field
      --ordering-contact string              ordering-contact field
      --request string                       JSON payload for additional optional fields not exposed as flags
      --secondary-account-number int         secondary-account-number field
      --secondary-additional-bandwidth int   secondary-additional-bandwidth field
      --secondary-metro string               secondary-metro field
      --software-package string              software-package field
      --term-length string                   term-length field
      --throughput int                       throughput field
      --throughput-unit string               throughput-unit field
      --vendor-package string                vendor-package field
      --virtual-device-uuid string           virtual-device-uuid field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

