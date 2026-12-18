# equinix internetaccessv2 eia-service

Manage eia-service resources

Commands for managing eia-service resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-equinix-internet-accessv2](#create-equinix-internet-accessv2) | Creates Equinix Internet Access Service |
| [delete-equinix-internet-access](#delete-equinix-internet-access) | Deletes Equinix Internet Access Service |
| [get-equinix-internet-access-service-details](#get-equinix-internet-access-service-details) | Get Equinix Internet Access Service details |
| [get-equinix-internet-access-services](#get-equinix-internet-access-services) | Get Equinix Internet Access Services |
| [update-equinix-internet-access](#update-equinix-internet-access) | Updates Equinix Internet Access Service |

## create-equinix-internet-accessv2

Creates Equinix Internet Access Service

By passing in the appropriate options, you can create Equinix Internet Access Service product. The entire request either succeeds or fails. In case of failure all the changes in the system are rolled back, so the system gets back to its stated before submitting the request

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv2 eia-service create-equinix-internet-accessv2 [flags]
```

**Options**

```
      --request string                                                                   JSON payload for additional optional fields not exposed as flags
      --service-create-request-additional-properties string                              service-create-request-additional-properties (JSON)
      --service-create-request-connections string                                        Collection of service connections uuids (JSON array)
      --service-create-request-description string                                        service-create-request-description
      --service-create-request-name string                                               service-create-request-name
      --service-create-request-order-additional-properties string                        service-create-request-order-additional-properties (JSON)
      --service-create-request-order-contacts string                                     service-create-request-order-contacts (JSON array)
      --service-create-request-order-purchase-order string                               service-create-request-order-purchase-order (JSON)
      --service-create-request-order-reference-number string                             service-create-request-order-reference-number
      --service-create-request-order-signature string                                    service-create-request-order-signature (JSON)
      --service-create-request-routing-protocol-routing-protocol-request-bgp string      service-create-request-routing-protocol-routing-protocol-request-bgp (JSON)
      --service-create-request-routing-protocol-routing-protocol-request-direct string   service-create-request-routing-protocol-routing-protocol-request-direct (JSON)
      --service-create-request-routing-protocol-routing-protocol-request-static string   service-create-request-routing-protocol-routing-protocol-request-static (JSON)
      --service-create-request-tags string                                               service-create-request-tags (JSON array)
      --service-create-request-type string                                               service-create-request-type
```

## delete-equinix-internet-access

Deletes Equinix Internet Access Service

Delete Equinix Internet Access product by passing the id of the service. The entire request either succeeds or fails. (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv2 eia-service delete-equinix-internet-access [flags]
```

**Options**

```
      --dry-run[=true|false]   dry-run field
      --request string         JSON payload for additional optional fields not exposed as flags
      --service-id string      Service identifier (required)
```

## get-equinix-internet-access-service-details

Get Equinix Internet Access Service details

Get Equinix Internet Access Service details. (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv2 eia-service get-equinix-internet-access-service-details [flags]
```

**Options**

```
      --request string      JSON payload for request body fields
      --service-id string   Service identifier (required)
```

## get-equinix-internet-access-services

Get Equinix Internet Access Services

Get Equinix Internet Access Services that match specified criteria. (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv2 eia-service get-equinix-internet-access-services [flags]
```

**Options**

```
      --limit float                                          limit field
      --offset float                                         offset field
      --request string                                       JSON payload for additional optional fields not exposed as flags
      --search-request-additional-properties string          search-request-additional-properties (JSON)
      --search-request-filter-additional-properties string   search-request-filter-additional-properties (JSON)
      --search-request-filter-and string                     search-request-filter-and (JSON array)
      --sort string                                          sort field
```

## update-equinix-internet-access

Updates Equinix Internet Access Service

#### Updates properties of Equinix Internet Access

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv2 eia-service update-equinix-internet-access [flags]
```

**Options**

```
      --change-operation-update string   change-operation-update field (JSON or string)
      --dry-run[=true|false]             dry-run field
      --request string                   JSON payload for additional optional fields not exposed as flags
      --service-id string                Service identifier (required)
```
