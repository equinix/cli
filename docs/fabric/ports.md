# equinix fabric ports

Manage ports resources

Commands for managing ports resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [add-to-lag](#add-to-lag) | Add to Lag |
| [create-port](#create-port) | Create Port |
| [delete-port](#delete-port) | Delete Port |
| [get-port-by-uuid](#get-port-by-uuid) | Get Port by ID |
| [get-ports](#get-ports) | Get All Ports |
| [get-vlans](#get-vlans) | Get Vlans |
| [search-ports](#search-ports) | Search Ports |
| [update-port-by-uuid](#update-port-by-uuid) | Update Port by ID |

## add-to-lag

Add to Lag

Add Physical Ports to Virtual Port. (Preview)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports add-to-lag [flags]
```

**Options**

```
      --bulk-physical-port-additional-properties string   bulk-physical-port-additional-properties (JSON)
      --bulk-physical-port-data string                    add physical ports to virtual port (JSON array)
      --port-id string                                    Port UUID (required)
      --request string                                    JSON payload for additional optional fields not exposed as flags
```

## create-port

Create Port

Creates Equinix Fabric™ Port

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports create-port [flags]
```

**Options**

```
      --dry-run[=true|false]                                            dry-run field
      --port-request-account-account-number int                         Account number
      --port-request-account-additional-properties string               port-request-account-additional-properties (JSON)
      --port-request-additional-properties string                       port-request-additional-properties (JSON)
      --port-request-bandwidth int                                      Equinix assigned response attribute for Port bandwidth in Mbps
                                                                        Deprecated
      --port-request-bmmr-type string                                   port-request-bmmr-type
      --port-request-connectivity-source-type string                    port-request-connectivity-source-type
      --port-request-demarcation-point-additional-properties string     port-request-demarcation-point-additional-properties (JSON)
      --port-request-demarcation-point-cabinet-unique-space-id string   Port cabinet unique space id
      --port-request-demarcation-point-cage-unique-space-id string      Port cage unique space id
      --port-request-demarcation-point-connector-type string            Port connector type
      --port-request-demarcation-point-ibx string                       A-side/Equinix ibx
      --port-request-demarcation-point-patch-panel string               Port patch panel
      --port-request-demarcation-point-patch-panel-name string          Port patch panel
                                                                        Deprecated
      --port-request-demarcation-point-patch-panel-port-a string        Port patch panel port A
      --port-request-demarcation-point-patch-panel-port-b string        Port patch panel port B
      --port-request-encapsulation-additional-properties string         port-request-encapsulation-additional-properties (JSON)
      --port-request-encapsulation-tag-protocol-id string               Port encapsulation tag protocol identifier
      --port-request-encapsulation-type string                          port-request-encapsulation-type
      --port-request-lag-enabled[=true|false]                           Indicates whether Link Aggregation Group (LAG) is enabled on this port
      --port-request-loas string                                        Port Loas (JSON array)
      --port-request-location-additional-properties string              port-request-location-additional-properties (JSON)
      --port-request-location-metro-code string                         port-request-location-metro-code
      --port-request-notifications string                               Notification preferences (JSON array)
      --port-request-order-additional-properties string                 port-request-order-additional-properties (JSON)
      --port-request-order-customer-reference-id string                 Customer order reference Id
      --port-request-order-purchase-order string                        port-request-order-purchase-order (JSON)
      --port-request-order-signature string                             port-request-order-signature (JSON)
      --port-request-package-additional-properties string               port-request-package-additional-properties (JSON)
      --port-request-package-code string                                port-request-package-code
      --port-request-physical-ports string                              Physical ports that implement this port (JSON array)
      --port-request-physical-ports-count int                           port-request-physical-ports-count
      --port-request-physical-ports-speed int                           Physical Ports Speed in Mbps
      --port-request-physical-ports-type string                         port-request-physical-ports-type
      --port-request-project-additional-properties string               port-request-project-additional-properties (JSON)
      --port-request-project-project-id string                          Subscriber-assigned project ID
      --port-request-redundancy-additional-properties string            port-request-redundancy-additional-properties (JSON)
      --port-request-redundancy-enabled[=true|false]                    Access point redundancy
      --port-request-redundancy-group string                            Port UUID of respective primary port
                                                                        Deprecated
      --port-request-redundancy-priority string                         port-request-redundancy-priority
      --port-request-service-code string                                port-request-service-code
      --port-request-service-type string                                Deprecated
      --port-request-tether-ibx string                                  z-side/Equinix ibx
      --port-request-type string                                        port-request-type
      --request string                                                  JSON payload for additional optional fields not exposed as flags
```

## delete-port

Delete Port

The API provides capability to delete a single port

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports delete-port [flags]
```

**Options**

```
      --dry-run[=true|false]   dry-run field
      --port-id string         Port UUID (required)
      --request string         JSON payload for additional optional fields not exposed as flags
```

## get-port-by-uuid

Get Port by ID

Get Port by ID returns details of assigned and available Equinix Fabric port for the specified user credentials. The metro code attribute in the response shows the origin of the proposed connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports get-port-by-uuid [flags]
```

**Options**

```
      --port-id string   Port UUID (required)
      --request string   JSON payload for request body fields
```

## get-ports

Get All Ports

Get All Ports returns details of all assigned and available ports for the specified user credentials. The metro attribute in the response shows the origin of the proposed connection

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports get-ports [flags]
```

**Options**

```
      --name string      name field
      --request string   JSON payload for additional optional fields not exposed as flags
```

## get-vlans

Get Vlans

The API provides capability to retrieve Vlans for a Port

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports get-vlans [flags]
```

**Options**

```
      --limit int          limit field
      --offset int         offset field
      --port-uuid string   Port UUID (required)
      --request string     JSON payload for additional optional fields not exposed as flags
```

## search-ports

Search Ports

The API provides capability to get list of user's virtual ports using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports search-ports [flags]
```

**Options**

```
      --port-v4-search-request-additional-properties string              port-v4-search-request-additional-properties (JSON)
      --port-v4-search-request-filter-additional-properties string       port-v4-search-request-filter-additional-properties (JSON)
      --port-v4-search-request-filter-and string                         port-v4-search-request-filter-and (JSON array)
      --port-v4-search-request-filter-operator string                    port-v4-search-request-filter-operator
      --port-v4-search-request-filter-or string                          port-v4-search-request-filter-or (JSON array)
      --port-v4-search-request-filter-property string                    port-v4-search-request-filter-property
      --port-v4-search-request-filter-values string                      port-v4-search-request-filter-values (JSON array)
      --port-v4-search-request-pagination-additional-properties string   port-v4-search-request-pagination-additional-properties (JSON)
      --port-v4-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --port-v4-search-request-pagination-offset int                     Index of the first element.
      --port-v4-search-request-sort string                               port-v4-search-request-sort (JSON array)
      --request string                                                   JSON payload for additional optional fields not exposed as flags
```

## update-port-by-uuid

Update Port by ID

Update Port by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric ports update-port-by-uuid [flags]
```

**Options**

```
      --dry-run[=true|false]           dry-run field
      --port-change-operation string   port-change-operation field (JSON or string)
      --port-id string                 Port UUID (required)
      --request string                 JSON payload for additional optional fields not exposed as flags
```
