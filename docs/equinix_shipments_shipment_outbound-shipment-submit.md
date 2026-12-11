## equinix shipments shipment outbound-shipment-submit

Created Outbound Shipment.

### Synopsis

This API is used to submit an Outbound Shipment order.

Use --request flag to provide optional JSON payload fields.

```
equinix shipments shipment outbound-shipment-submit [flags]
```

### Options

```
      --authorization string                                       authorization field
      --body-additional-properties string                          body-additional-properties (JSON)
      --body-attachments string                                    Attachments (JSON array)
      --body-contacts string                                       body-contacts (JSON array)
      --body-customer-reference-number string                      You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page. (JSON)
      --body-ibx-location-additional-properties string             body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                             body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                               body-ibx-location-ibx
      --body-purchase-order-additional-properties string           body-purchase-order-additional-properties (JSON)
      --body-purchase-order-end-date string                        body-purchase-order-end-date (JSON)
      --body-purchase-order-number string                          Purchase Order Number
      --body-purchase-order-price string                           body-purchase-order-price (JSON)
      --body-purchase-order-start-date string                      body-purchase-order-start-date (JSON)
      --body-service-details-additional-properties string          body-service-details-additional-properties (JSON)
      --body-service-details-estimated-date-time string            body-service-details-estimated-date-time (JSON)
      --body-service-details-outbound-request-description string   body-service-details-outbound-request-description
      --body-service-details-shipment-details string               body-service-details-shipment-details (JSON)
  -h, --help[=true|false]                                          help for outbound-shipment-submit
      --request string                                             JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix shipments shipment](equinix_shipments_shipment.md)	 - Manage shipment resources

