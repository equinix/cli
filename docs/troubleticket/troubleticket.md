# equinix troubleticket troubleticket

Manage troubleticket resources

Commands for managing troubleticket resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-location](#get-location) | Get Locations(ibx, cage) Details for Trouble Ticket Based on Trouble Ticket Permission for User |
| [get-trouble-ticket-type](#get-trouble-ticket-type) | Get list of all Equinix Trouble Ticket Types |
| [place-trouble-ticket-order](#place-trouble-ticket-order) | If you are experiencing an issue that is impacting your service, please enter your information and submit a trouble ticket |

## get-location

Get Locations(ibx, cage) Details for Trouble Ticket  Based on Trouble Ticket Permission for User

This API returns list of permissible to ibx/cage/account/cabinets

Use --request flag to provide optional JSON payload fields.

```
equinix troubleticket troubleticket get-location [flags]
```

**Options**

```
      --authorization string   authorization field
      --cages string           cages field
      --detail[=true|false]    detail field
      --ibxs string            ibxs field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## get-trouble-ticket-type

Get list of all Equinix Trouble Ticket Types

This operation will return all Equinix trouble ticket problems categories and corresponding details. API can be filtered by trouble ticket category.

Use --request flag to provide optional JSON payload fields.

```
equinix troubleticket troubleticket get-trouble-ticket-type [flags]
```

**Options**

```
      --authorization string   authorization field
      --category string        category field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## place-trouble-ticket-order

If you are experiencing an issue that is impacting your service, please enter your information and submit a trouble ticket

If you are experiencing an issue that is impacting your service, please enter your information and submit a trouble ticket

Use --request flag to provide optional JSON payload fields.

```
equinix troubleticket troubleticket place-trouble-ticket-order [flags]
```

**Options**

```
      --authorization string                                                                     authorization field
      --body-additional-properties string                                                        body-additional-properties (JSON)
      --body-attachments string                                                                  Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API (JSON array)
      --body-contacts string                                                                     Use this array to pass ordering contact, notification contacts and technical contact. Ordering contact and notification contact are mandatory.Only one ordering contact, technical contact are allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal (JSON array)
      --body-customer-reference-number string                                                    You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string                                           body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                                                           body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                                                             body-ibx-location-ibx
      --body-service-details-additional-details string                                           Use this field to enter any information that applies to this trouble ticket request.
      --body-service-details-additional-properties string                                        body-service-details-additional-properties (JSON)
      --body-service-details-call-from-cage[=true|false]                                         Allow the technician to call from the cage.
      --body-service-details-incident-date-time string                                           body-service-details-incident-date-time (JSON)
      --body-service-details-need-support-from-a-submarine-cable-station-engineer[=true|false]   This flag is only applicable to Submarine Cable IBXs
      --body-service-details-problem-code string                                                 body-service-details-problem-code
      --body-service-details-service-name string                                                 Subcategory for managed services. It will be a mandatory field for managed services trouble ticket
      --request string                                                                           JSON payload for additional optional fields not exposed as flags
```
