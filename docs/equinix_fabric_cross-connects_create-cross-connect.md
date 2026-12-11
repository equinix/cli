## equinix fabric cross-connects create-cross-connect

Create Cross Connect

### Synopsis

The API provides capability to create a new Cross Connect.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects create-cross-connect [flags]
```

### Options

```
      --create-cross-connect-a-side-additional-properties string              create-cross-connect-a-side-additional-properties (JSON)
      --create-cross-connect-a-side-demarcation-point string                  create-cross-connect-a-side-demarcation-point (JSON)
      --create-cross-connect-additional-properties string                     create-cross-connect-additional-properties (JSON)
      --create-cross-connect-attachments string                               Additional Attachments. (JSON array)
      --create-cross-connect-bmmr-type string                                 Required when connecting to a BMMR. <br> Use EQUINIX when BMMR Extension is required and Equinix installs it, or SELF when you install it yourself.
      --create-cross-connect-circuit-id string                                Circuit identifier of the Cross Connect.
      --create-cross-connect-name string                                      A short, descriptive name for this Cross Connect.
      --create-cross-connect-notes string                                     Additional Note. (JSON array)
      --create-cross-connect-notifications string                             Preferences for notifications on Cross Connect configuration or status changes. (JSON array)
      --create-cross-connect-order-additional-properties string               create-cross-connect-order-additional-properties (JSON)
      --create-cross-connect-order-customer-reference-id string               Customer Reference Identifier.
      --create-cross-connect-order-order-line-item-number string              Order Line Item Number.
      --create-cross-connect-order-order-number string                        Order Number.
      --create-cross-connect-order-purchase-order string                      create-cross-connect-order-purchase-order (JSON)
      --create-cross-connect-redundancy-additional-properties string          create-cross-connect-redundancy-additional-properties (JSON)
      --create-cross-connect-redundancy-group string                          Redundancy group identifier. When placing a diverse Cross Connect against an existing one, provide either this identifier or the serial number of the existing Cross Connect.
      --create-cross-connect-redundancy-priority string                       create-cross-connect-redundancy-priority
      --create-cross-connect-schedule-additional-properties string            create-cross-connect-schedule-additional-properties (JSON)
      --create-cross-connect-schedule-auto-convert-to-standard[=true|false]   Applicable only when the code is EXPEDITE. When true, Equinix schedules the Cross Connect as STANDARD when no EXPEDITE scheduling is available.
      --create-cross-connect-schedule-code string                             create-cross-connect-schedule-code
      --create-cross-connect-schedule-readiness-date-time string              create-cross-connect-schedule-readiness-date-time (JSON)
      --create-cross-connect-schedule-requested-date-time string              create-cross-connect-schedule-requested-date-time (JSON)
      --create-cross-connect-schedule-type string                             create-cross-connect-schedule-type
      --create-cross-connect-services string                                  Cross Connect Services. (JSON array)
      --create-cross-connect-type string                                      create-cross-connect-type
      --create-cross-connect-z-side-additional-properties string              create-cross-connect-z-side-additional-properties (JSON)
      --create-cross-connect-z-side-demarcation-point string                  create-cross-connect-z-side-demarcation-point (JSON)
      --create-cross-connect-z-side-loa string                                create-cross-connect-z-side-loa (JSON)
      --create-cross-connect-z-side-location string                           create-cross-connect-z-side-location (JSON)
  -h, --help[=true|false]                                                     help for create-cross-connect
      --request string                                                        JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric cross-connects](equinix_fabric_cross-connects.md)	 - Manage cross-connects resources

