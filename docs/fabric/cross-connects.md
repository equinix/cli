# equinix fabric cross-connects

Manage cross-connects resources

Commands for managing cross-connects resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-cross-connect](#create-cross-connect) | Create Cross Connect |
| [create-diverse-cross-connect](#create-diverse-cross-connect) | Create Diverse Cross Connect |
| [get-cross-connect-action-by-uuid](#get-cross-connect-action-by-uuid) | Get Cross Connect Action by Action ID |
| [get-cross-connect-attachments-by-uuid](#get-cross-connect-attachments-by-uuid) | Get Cross Connect Attachments |
| [get-cross-connect-by-uuid](#get-cross-connect-by-uuid) | Get Cross Connect |
| [get-cross-connect-notes-by-uuid](#get-cross-connect-notes-by-uuid) | Get Cross Connect Notes |
| [get-cross-connect-schedules-by-uuid](#get-cross-connect-schedules-by-uuid) | Get Cross Connect Schedules |
| [get-cross-connect-services-by-uuid](#get-cross-connect-services-by-uuid) | Get Cross Connect Services |
| [perform-cross-connect-action](#perform-cross-connect-action) | Cross Connect Actions |
| [search-cross-connect-action](#search-cross-connect-action) | Search Cross Connect Actions |
| [search-cross-connect-schedules](#search-cross-connect-schedules) | Search Cross Connect Schedules |
| [search-cross-connects](#search-cross-connects) | Search Cross Connects |

## create-cross-connect

Create Cross Connect

The API provides capability to create a new Cross Connect.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects create-cross-connect [flags]
```

**Options**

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
      --request string                                                        JSON payload for additional optional fields not exposed as flags
```

## create-diverse-cross-connect

Create Diverse Cross Connect

The API provides capability to create several Cross Connects in a single order - a diverse pair where the PRIMARY and the SECONDARY Cross Connect are placed at the same time, or multiple Cross Connects by sending one entry per Cross Connect.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects create-diverse-cross-connect [flags]
```

**Options**

```
      --diverse-cross-connect-request-additional-properties string   diverse-cross-connect-request-additional-properties (JSON)
      --diverse-cross-connect-request-data string                    For a diverse pair, send two entries - one with redundancy.priority PRIMARY and one with SECONDARY - and omit redundancy.group, which Equinix assigns. (JSON array)
      --request string                                               JSON payload for additional optional fields not exposed as flags
```

## get-cross-connect-action-by-uuid

Get Cross Connect Action by Action ID

The API provides capability to fetch Cross Connect action details by Action ID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects get-cross-connect-action-by-uuid [flags]
```

**Options**

```
      --action-id string          Cross Connect Action UUID. (required)
      --cross-connect-id string   Cross Connect UUID. (required)
      --request string            JSON payload for request body fields
```

## get-cross-connect-attachments-by-uuid

Get Cross Connect Attachments

The API provides capability to get the documents attached to a Cross Connect by Cross Connect ID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects get-cross-connect-attachments-by-uuid [flags]
```

**Options**

```
      --cross-connect-id string   Cross Connect UUID. (required)
      --request string            JSON payload for request body fields
```

## get-cross-connect-by-uuid

Get Cross Connect

The API provides capability to get Cross Connect details by Cross Connect ID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects get-cross-connect-by-uuid [flags]
```

**Options**

```
      --cross-connect-id string   Cross Connect UUID. (required)
      --request string            JSON payload for request body fields
```

## get-cross-connect-notes-by-uuid

Get Cross Connect Notes

The API provides capability to get the notes added to a Cross Connect by Cross Connect ID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects get-cross-connect-notes-by-uuid [flags]
```

**Options**

```
      --cross-connect-id string   Cross Connect UUID. (required)
      --limit int                 limit field
      --offset int                offset field
      --request string            JSON payload for additional optional fields not exposed as flags
```

## get-cross-connect-schedules-by-uuid

Get Cross Connect Schedules

The API provides capability to get the schedules of a Cross Connect by Cross Connect ID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects get-cross-connect-schedules-by-uuid [flags]
```

**Options**

```
      --cross-connect-id string   Cross Connect UUID. (required)
      --request string            JSON payload for request body fields
```

## get-cross-connect-services-by-uuid

Get Cross Connect Services

The API provides capability to get the services ordered alongside a Cross Connect by Cross Connect ID.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects get-cross-connect-services-by-uuid [flags]
```

**Options**

```
      --cross-connect-id string   Cross Connect UUID. (required)
      --request string            JSON payload for request body fields
```

## perform-cross-connect-action

Cross Connect Actions

The API provides capability to perform an action on a Cross Connect that is in the PENDING_ACTION state. The applicable action types are listed in the allowedActions of the Cross Connect.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects perform-cross-connect-action [flags]
```

**Options**

```
      --cross-connect-action-request-additional-properties string                      cross-connect-action-request-additional-properties (JSON)
      --cross-connect-action-request-data-additional-properties string                 cross-connect-action-request-data-additional-properties (JSON)
      --cross-connect-action-request-data-attachments string                           Applicable for XC_INFORMATION_UPDATE and XC_DEINSTALL. (JSON array)
      --cross-connect-action-request-data-live-traffic-consent-provided[=true|false]   Applicable for XC_DEINSTALL. Confirms the customer consents to the removal even though the Cross Connect may still be carrying live traffic.
      --cross-connect-action-request-data-notes string                                 Applicable for XC_INFORMATION_UPDATE and XC_DEINSTALL. (JSON array)
      --cross-connect-action-request-data-notifications string                         Applicable for XC_DEINSTALL. The contacts are appended to the ones already held on the Cross Connect. (JSON array)
      --cross-connect-action-request-data-order string                                 cross-connect-action-request-data-order (JSON)
      --cross-connect-action-request-data-schedule string                              cross-connect-action-request-data-schedule (JSON)
      --cross-connect-action-request-data-services string                              Applicable for XC_DEINSTALL. Only XC_PATCH_EQUIPMENT is supported for deinstall. (JSON array)
      --cross-connect-action-request-type string                                       cross-connect-action-request-type
      --cross-connect-id string                                                        Cross Connect UUID. (required)
      --request string                                                                 JSON payload for additional optional fields not exposed as flags
```

## search-cross-connect-action

Search Cross Connect Actions

The API provides capability to get list of Cross Connect Actions using search criteria, including optional filtering, pagination and sorting.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects search-cross-connect-action [flags]
```

**Options**

```
      --cross-connect-action-search-request-additional-properties string              cross-connect-action-search-request-additional-properties (JSON)
      --cross-connect-action-search-request-filter-additional-properties string       cross-connect-action-search-request-filter-additional-properties (JSON)
      --cross-connect-action-search-request-filter-and string                         cross-connect-action-search-request-filter-and (JSON array)
      --cross-connect-action-search-request-pagination-additional-properties string   cross-connect-action-search-request-pagination-additional-properties (JSON)
      --cross-connect-action-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cross-connect-action-search-request-pagination-offset int                     Index of the first element.
      --cross-connect-action-search-request-sort string                               cross-connect-action-search-request-sort (JSON array)
      --cross-connect-id string                                                       Cross Connect UUID. (required)
      --request string                                                                JSON payload for additional optional fields not exposed as flags
```

## search-cross-connect-schedules

Search Cross Connect Schedules

The API provides capability to search the Cross Connect schedule windows offered at an IBX, including optional filtering, pagination and sorting.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects search-cross-connect-schedules [flags]
```

**Options**

```
      --cross-connect-schedule-search-request-additional-properties string              cross-connect-schedule-search-request-additional-properties (JSON)
      --cross-connect-schedule-search-request-filter-additional-properties string       cross-connect-schedule-search-request-filter-additional-properties (JSON)
      --cross-connect-schedule-search-request-filter-and string                         cross-connect-schedule-search-request-filter-and (JSON array)
      --cross-connect-schedule-search-request-pagination-additional-properties string   cross-connect-schedule-search-request-pagination-additional-properties (JSON)
      --cross-connect-schedule-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cross-connect-schedule-search-request-pagination-offset int                     Index of the first element.
      --cross-connect-schedule-search-request-sort string                               cross-connect-schedule-search-request-sort (JSON array)
      --request string                                                                  JSON payload for additional optional fields not exposed as flags
```

## search-cross-connects

Search Cross Connects

The API provides capability to get list of user's Cross Connects using search criteria, including optional filtering, pagination and sorting.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects search-cross-connects [flags]
```

**Options**

```
      --cross-connect-search-request-additional-properties string              cross-connect-search-request-additional-properties (JSON)
      --cross-connect-search-request-filter-additional-properties string       cross-connect-search-request-filter-additional-properties (JSON)
      --cross-connect-search-request-filter-and string                         cross-connect-search-request-filter-and (JSON array)
      --cross-connect-search-request-pagination-additional-properties string   cross-connect-search-request-pagination-additional-properties (JSON)
      --cross-connect-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --cross-connect-search-request-pagination-offset int                     Index of the first element.
      --cross-connect-search-request-sort string                               cross-connect-search-request-sort (JSON array)
      --request string                                                         JSON payload for additional optional fields not exposed as flags
```
