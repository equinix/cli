## equinix shipments shipment shipment-pending

Pending Storage Order

### Synopsis

This API is used to submit the Pending Inbound Shipment order.

Use --request flag to provide optional JSON payload fields.

```
equinix shipments shipment shipment-pending [flags]
```

### Options

```
      --authorization string                authorization field
      --body-additional-properties string   body-additional-properties (JSON)
      --body-contacts string                body-contacts (JSON array)
      --body-shipment-details string        body-shipment-details (JSON array)
  -h, --help[=true|false]                   help for shipment-pending
      --request string                      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix shipments shipment](equinix_shipments_shipment.md)	 - Manage shipment resources

