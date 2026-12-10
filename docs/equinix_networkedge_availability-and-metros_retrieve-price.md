## equinix networkedge availability-and-metros retrieve-price

Calculate Price

### Synopsis

Returns the price of a virtual device and license based on account number and other fields. Please note that the listed price does not include the price of any optional features added to the device, some of which are charged.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros retrieve-price [flags]
```

### Options

```
      --account-number int                   account-number field
      --account-ucm-id string                account-ucm-id field
      --additional-bandwidth int             additional-bandwidth field
      --core int                             core field
      --device-management-type string        device-management-type field
  -h, --help[=true|false]                    help for retrieve-price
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

