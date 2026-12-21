# equinix shipments shipment

Manage shipment resources

Commands for managing shipment resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-location](#get-location) | Get Locations(ibx, cage) Details for Shipment Based on Place Shipment Permission for User |
| [outbound-shipment-submit](#outbound-shipment-submit) | Created Outbound Shipment. |
| [shipment-inbound](#shipment-inbound) | Inbound Shipment Order |
| [shipment-pending](#shipment-pending) | Pending Storage Order |

## get-location

Get Locations(ibx, cage) Details for Shipment  Based on Place Shipment Permission for User

This API is use to check user's permission's & access to ibx

Use --request flag to provide optional JSON payload fields.

```
equinix shipments shipment get-location [flags]
```

**Options**

```
      --authorization string   authorization field
      --cages string           cages field
      --detail[=true|false]    detail field
      --ibxs string            ibxs field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## outbound-shipment-submit

Created Outbound Shipment.

This API is used to submit an Outbound Shipment order.

Use --request flag to provide optional JSON payload fields.

```
equinix shipments shipment outbound-shipment-submit [flags]
```

**Options**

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
      --request string                                             JSON payload for additional optional fields not exposed as flags
```

## shipment-inbound

Inbound Shipment Order

This API is used to submit an Inbound Shipment order.

Use --request flag to provide optional JSON payload fields.

```
equinix shipments shipment shipment-inbound [flags]
```

**Options**

```
      --authorization string                                      authorization field
      --body-additional-properties string                         body-additional-properties (JSON)
      --body-attachments string                                   Attachments (JSON array)
      --body-contacts string                                      Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. Only username and contactType are valid for ordering and notification contacts, all other attributes will be ignored. <br> <br> Technical contact is optional. workPhoneCountryCode, workPhone and workPhonePrefToCall attributes are mandatory for Technical Contact(when Provided).  <br><br>  If notification contact is not available to pass, please use ordering contact as notification contact also. <br> (JSON array)
      --body-customer-reference-number string                     You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page. (JSON)
      --body-ibx-location-additional-properties string            body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                            body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                              body-ibx-location-ibx
      --body-purchase-order-additional-properties string          body-purchase-order-additional-properties (JSON)
      --body-purchase-order-end-date string                       body-purchase-order-end-date (JSON)
      --body-purchase-order-number string                         Purchase Order Number
      --body-purchase-order-price string                          body-purchase-order-price (JSON)
      --body-purchase-order-start-date string                     body-purchase-order-start-date (JSON)
      --body-service-details-additional-properties string         body-service-details-additional-properties (JSON)
      --body-service-details-deliver-to-cage[=true|false]         Deliver To cage
      --body-service-details-estimated-date-time string           body-service-details-estimated-date-time (JSON)
      --body-service-details-inbound-request-description string   Scope of work
      --body-service-details-shipment-details string              body-service-details-shipment-details (JSON)
      --body-service-details-storage-id string                    Storage ID
      --request string                                            JSON payload for additional optional fields not exposed as flags
```

## shipment-pending

Pending Storage Order

This API is used to submit the Pending Inbound Shipment order.

Use --request flag to provide optional JSON payload fields.

```
equinix shipments shipment shipment-pending [flags]
```

**Options**

```
      --authorization string                authorization field
      --body-additional-properties string   body-additional-properties (JSON)
      --body-contacts string                body-contacts (JSON array)
      --body-shipment-details string        body-shipment-details (JSON array)
      --request string                      JSON payload for additional optional fields not exposed as flags
```
