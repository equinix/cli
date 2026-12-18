# equinix internetaccessv1 eia-service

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
| [create-equinix-internet-access](#create-equinix-internet-access) | Creates Equinix Internet Access Service |
| [delete-equinix-internet-access](#delete-equinix-internet-access) | Deletes Equinix Internet Access Service |
| [get-equinix-internet-access-service-details](#get-equinix-internet-access-service-details) | Get Equinix Internet Access Service details |
| [get-equinix-internet-access-services](#get-equinix-internet-access-services) | Get Equinix Internet Access Services |

## create-equinix-internet-access

Creates Equinix Internet Access Service

By passing in the appropriate options, you can create Equinix Internet Access Service product. The entire request either succeeds or fails. In case of failure all the changes in the system are rolled back, so the system gets back to its stated before submitting the request

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 eia-service create-equinix-internet-access [flags]
```

**Options**

```
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --service-request-account-account-number string          Billing account number
      --service-request-account-additional-properties string   service-request-account-additional-properties (JSON)
      --service-request-additional-properties string           service-request-additional-properties (JSON)
      --service-request-bandwidth int                          Service bandwidth in Mbps
      --service-request-billing string                         service-request-billing
      --service-request-connections string                     Collection of service connections (JSON array)
      --service-request-description string                     Description of the service instance
      --service-request-draft[=true|false]                     service-request-draft
      --service-request-min-bandwidth-commit int               Service min bandwidth commit in Mbps
      --service-request-name string                            Name of the service instance
      --service-request-order-additional-properties string     service-request-order-additional-properties (JSON)
      --service-request-order-contacts string                  service-request-order-contacts (JSON array)
      --service-request-order-draft[=true|false]               service-request-order-draft
      --service-request-order-purchase-order string            service-request-order-purchase-order (JSON)
      --service-request-order-reference-number string          service-request-order-reference-number
      --service-request-order-signature string                 service-request-order-signature (JSON)
      --service-request-order-tags string                      service-request-order-tags (JSON array)
      --service-request-project-additional-properties string   service-request-project-additional-properties (JSON)
      --service-request-project-project-id string              Customer Resource Hierarchy Project identifier
      --service-request-routing-protocols string               Collection of routing protocols (JSON array)
      --service-request-tags string                            service-request-tags (JSON array)
      --service-request-type string                            service-request-type
      --service-request-use-case string                        service-request-use-case
```

## delete-equinix-internet-access

Deletes Equinix Internet Access Service

Delete Equinix Internet Access product by passing the id of the service. The entire request either succeeds or fails.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 eia-service delete-equinix-internet-access [flags]
```

**Options**

```
      --dry-run[=true|false]   dry-run field
      --request string         JSON payload for additional optional fields not exposed as flags
      --service-id string      Service identifier (required)
```

## get-equinix-internet-access-service-details

Get Equinix Internet Access Service details

Get Equinix Internet Access Service details.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 eia-service get-equinix-internet-access-service-details [flags]
```

**Options**

```
      --request string        JSON payload for request body fields
      --service-uuid string   Service identifier (required)
```

## get-equinix-internet-access-services

Get Equinix Internet Access Services

Get Equinix Internet Access Services that match specified criteria.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 eia-service get-equinix-internet-access-services [flags]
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
