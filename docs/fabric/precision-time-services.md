# equinix fabric precision-time-services

Manage precision-time-services resources

Commands for managing precision-time-services resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-time-services](#create-time-services) | Create Time Service |
| [delete-time-service-by-id](#delete-time-service-by-id) | Delete Time Service by ID |
| [fulfill-time-services](#fulfill-time-services) | Update Time Service |
| [get-time-services-by-id](#get-time-services-by-id) | Get Time Service by ID |
| [get-time-services-connections-by-service-id](#get-time-services-connections-by-service-id) | Get Connection Links |
| [search-time-services](#search-time-services) | Search Time Services |
| [update-time-services-by-id](#update-time-services-by-id) | Update Time Service by ID |

## create-time-services

Create Time Service

The API provides capability to create Precision Time service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services create-time-services [flags]
```

**Options**

```
      --precision-time-service-request-additional-properties string                              precision-time-service-request-additional-properties (JSON)
      --precision-time-service-request-connections string                                        precision-time-service-request-connections (JSON array)
      --precision-time-service-request-ipv4-additional-properties string                         precision-time-service-request-ipv4-additional-properties (JSON)
      --precision-time-service-request-ipv4-default-gateway string                               Gateway Interface IP address
      --precision-time-service-request-ipv4-network-mask string                                  Network Mask
      --precision-time-service-request-ipv4-primary string                                       Primary Timing Server IP Address
      --precision-time-service-request-ipv4-secondary string                                     Secondary Timing Server IP Address
      --precision-time-service-request-name string                                               Precision Time Service name.
      --precision-time-service-request-ntp-advanced-configuration string                         NTP Advanced configuration - MD5 Authentication. (JSON array)
      --precision-time-service-request-order-additional-properties string                        precision-time-service-request-order-additional-properties (JSON)
      --precision-time-service-request-order-customer-reference-number string                    Customer reference number
      --precision-time-service-request-order-order-number string                                 Order Reference Number
      --precision-time-service-request-order-purchase-order-number string                        Purchase order number
      --precision-time-service-request-package-additional-properties string                      precision-time-service-request-package-additional-properties (JSON)
      --precision-time-service-request-package-code string                                       precision-time-service-request-package-code
      --precision-time-service-request-project-additional-properties string                      precision-time-service-request-project-additional-properties (JSON)
      --precision-time-service-request-project-project-id string                                 Subscriber-assigned project ID
      --precision-time-service-request-ptp-advanced-configuration-additional-properties string   precision-time-service-request-ptp-advanced-configuration-additional-properties (JSON)
      --precision-time-service-request-ptp-advanced-configuration-domain int                     The PTP domain value.
      --precision-time-service-request-ptp-advanced-configuration-grant-time int                 Unicast Grant Time in seconds. For Multicast and Hybrid transport modes, grant time defaults to 300 seconds. For Unicast mode, grant time can be between 30 to 7200.
      --precision-time-service-request-ptp-advanced-configuration-log-announce-interval int      precision-time-service-request-ptp-advanced-configuration-log-announce-interval
      --precision-time-service-request-ptp-advanced-configuration-log-delay-req-interval int     precision-time-service-request-ptp-advanced-configuration-log-delay-req-interval
      --precision-time-service-request-ptp-advanced-configuration-log-sync-interval int          precision-time-service-request-ptp-advanced-configuration-log-sync-interval
      --precision-time-service-request-ptp-advanced-configuration-priority1 int                  The priority1 value determines the best primary clock, Lower value indicates higher priority.
      --precision-time-service-request-ptp-advanced-configuration-priority2 int                  The priority2 value differentiates and prioritizes the primary clock to avoid confusion when priority1-value is the same for different primary clocks in a network.
      --precision-time-service-request-ptp-advanced-configuration-time-scale string              precision-time-service-request-ptp-advanced-configuration-time-scale
      --precision-time-service-request-ptp-advanced-configuration-transport-mode string          precision-time-service-request-ptp-advanced-configuration-transport-mode
      --precision-time-service-request-type string                                               precision-time-service-request-type
      --request string                                                                           JSON payload for additional optional fields not exposed as flags
```

## delete-time-service-by-id

Delete Time Service by ID

The API provides capability to delete Precision Time Service by service id

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services delete-time-service-by-id [flags]
```

**Options**

```
      --request string      JSON payload for request body fields
      --service-id string   Service UUID (required)
```

## fulfill-time-services

Update Time Service

The API provides capability to Configure/Fulfill the Precision Time Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services fulfill-time-services [flags]
```

**Options**

```
      --precision-time-service-request-additional-properties string                              precision-time-service-request-additional-properties (JSON)
      --precision-time-service-request-connections string                                        precision-time-service-request-connections (JSON array)
      --precision-time-service-request-ipv4-additional-properties string                         precision-time-service-request-ipv4-additional-properties (JSON)
      --precision-time-service-request-ipv4-default-gateway string                               Gateway Interface IP address
      --precision-time-service-request-ipv4-network-mask string                                  Network Mask
      --precision-time-service-request-ipv4-primary string                                       Primary Timing Server IP Address
      --precision-time-service-request-ipv4-secondary string                                     Secondary Timing Server IP Address
      --precision-time-service-request-name string                                               Precision Time Service name.
      --precision-time-service-request-ntp-advanced-configuration string                         NTP Advanced configuration - MD5 Authentication. (JSON array)
      --precision-time-service-request-order-additional-properties string                        precision-time-service-request-order-additional-properties (JSON)
      --precision-time-service-request-order-customer-reference-number string                    Customer reference number
      --precision-time-service-request-order-order-number string                                 Order Reference Number
      --precision-time-service-request-order-purchase-order-number string                        Purchase order number
      --precision-time-service-request-package-additional-properties string                      precision-time-service-request-package-additional-properties (JSON)
      --precision-time-service-request-package-code string                                       precision-time-service-request-package-code
      --precision-time-service-request-project-additional-properties string                      precision-time-service-request-project-additional-properties (JSON)
      --precision-time-service-request-project-project-id string                                 Subscriber-assigned project ID
      --precision-time-service-request-ptp-advanced-configuration-additional-properties string   precision-time-service-request-ptp-advanced-configuration-additional-properties (JSON)
      --precision-time-service-request-ptp-advanced-configuration-domain int                     The PTP domain value.
      --precision-time-service-request-ptp-advanced-configuration-grant-time int                 Unicast Grant Time in seconds. For Multicast and Hybrid transport modes, grant time defaults to 300 seconds. For Unicast mode, grant time can be between 30 to 7200.
      --precision-time-service-request-ptp-advanced-configuration-log-announce-interval int      precision-time-service-request-ptp-advanced-configuration-log-announce-interval
      --precision-time-service-request-ptp-advanced-configuration-log-delay-req-interval int     precision-time-service-request-ptp-advanced-configuration-log-delay-req-interval
      --precision-time-service-request-ptp-advanced-configuration-log-sync-interval int          precision-time-service-request-ptp-advanced-configuration-log-sync-interval
      --precision-time-service-request-ptp-advanced-configuration-priority1 int                  The priority1 value determines the best primary clock, Lower value indicates higher priority.
      --precision-time-service-request-ptp-advanced-configuration-priority2 int                  The priority2 value differentiates and prioritizes the primary clock to avoid confusion when priority1-value is the same for different primary clocks in a network.
      --precision-time-service-request-ptp-advanced-configuration-time-scale string              precision-time-service-request-ptp-advanced-configuration-time-scale
      --precision-time-service-request-ptp-advanced-configuration-transport-mode string          precision-time-service-request-ptp-advanced-configuration-transport-mode
      --precision-time-service-request-type string                                               precision-time-service-request-type
      --request string                                                                           JSON payload for additional optional fields not exposed as flags
      --service-id string                                                                        Service UUID (required)
```

## get-time-services-by-id

Get Time Service by ID

The API provides capability to get Precision Time Service details

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services get-time-services-by-id [flags]
```

**Options**

```
      --request string      JSON payload for request body fields
      --service-id string   Service UUID (required)
```

## get-time-services-connections-by-service-id

Get Connection Links

The API provides capability to get prevision timing service's details

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services get-time-services-connections-by-service-id [flags]
```

**Options**

```
      --request string      JSON payload for request body fields
      --service-id string   Service UUID (required)
```

## search-time-services

Search Time Services

The API provides capability to get list of user's Time Services using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services search-time-services [flags]
```

**Options**

```
      --request string                                                         JSON payload for additional optional fields not exposed as flags
      --time-services-search-request-additional-properties string              time-services-search-request-additional-properties (JSON)
      --time-services-search-request-filter-additional-properties string       time-services-search-request-filter-additional-properties (JSON)
      --time-services-search-request-filter-and string                         time-services-search-request-filter-and (JSON array)
      --time-services-search-request-pagination-additional-properties string   time-services-search-request-pagination-additional-properties (JSON)
      --time-services-search-request-pagination-limit int                      Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --time-services-search-request-pagination-offset int                     Index of the first element.
      --time-services-search-request-sort string                               time-services-search-request-sort (JSON array)
```

## update-time-services-by-id

Update Time Service by ID

The API provides capability to update Precision Time Service by service id

Use --request flag to provide optional JSON payload fields.

```
equinix fabric precision-time-services update-time-services-by-id [flags]
```

**Options**

```
      --precision-time-change-operation string   precision-time-change-operation field (JSON or string)
      --request string                           JSON payload for additional optional fields not exposed as flags
      --service-id string                        Service UUID (required)
```
