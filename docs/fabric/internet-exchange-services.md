# equinix fabric internet-exchange-services

Manage internet-exchange-services resources

Commands for managing internet-exchange-services resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-exchange-service](#create-exchange-service) | Create Internet Exchange Service |
| [create-exchange-service-action](#create-exchange-service-action) | Create Internet Exchange Service Action |
| [get-exchange-service-by-id](#get-exchange-service-by-id) | Get Internet Exchange Service |
| [search-exchange-service](#search-exchange-service) | Search Internet Exchange Services |
| [update-exchange-service-by-id](#update-exchange-service-by-id) | Update Internet Exchange Service |

## create-exchange-service

Create Internet Exchange Service

This API provides capability to create Internet Exchange Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-exchange-services create-exchange-service [flags]
```

**Options**

```
      --exchange-service-create-request-account-account-name string                              Account name
      --exchange-service-create-request-account-account-number int                               Account number
      --exchange-service-create-request-account-additional-properties string                     exchange-service-create-request-account-additional-properties (JSON)
      --exchange-service-create-request-account-global-cust-id string                            Account name
                                                                                                 Deprecated
      --exchange-service-create-request-account-global-org-id string                             Global organization identifier
      --exchange-service-create-request-account-global-organization-name string                  Global organization name
      --exchange-service-create-request-account-org-id int                                       Customer organization identifier
      --exchange-service-create-request-account-organization-name string                         Customer organization name
      --exchange-service-create-request-account-reseller-account-name string                     Reseller account name
      --exchange-service-create-request-account-reseller-account-number int                      Reseller account number
      --exchange-service-create-request-account-reseller-org-id int                              Reseller customer organization identifier
      --exchange-service-create-request-account-reseller-ucm-id string                           Reseller account ucmId
      --exchange-service-create-request-account-ucm-id string                                    Account ucmId
      --exchange-service-create-request-additional-properties string                             exchange-service-create-request-additional-properties (JSON)
      --exchange-service-create-request-description string                                       Customer-provided internet exchange service description
      --exchange-service-create-request-name string                                              Customer-provided internet exchange service name
      --exchange-service-create-request-notifications string                                     Preferences for notifications on Internet Exchange Service configuration or status changes (JSON array)
      --exchange-service-create-request-order-additional-properties string                       exchange-service-create-request-order-additional-properties (JSON)
      --exchange-service-create-request-order-customer-reference-id string                       Your own reference for this Exchange Service.
      --exchange-service-create-request-order-domain-order-number string                         product domain Order Number for Sales Assisted Order
      --exchange-service-create-request-order-order-id string                                    Equinix-assigned order identifier.
      --exchange-service-create-request-order-order-line-item-number string                      Order Reference Number for Sales Assisted Order
      --exchange-service-create-request-order-order-number string                                Equinix order reference number.
      --exchange-service-create-request-order-purchase-order-number string                       Purchase order number reference.
      --exchange-service-create-request-order-uuid string                                        Equinix-assigned order identifier, this is a derived response attribute
      --exchange-service-create-request-project-additional-properties string                     exchange-service-create-request-project-additional-properties (JSON)
      --exchange-service-create-request-project-project-id string                                Subscriber-assigned project ID
      --exchange-service-create-request-public-peering-connection-additional-properties string   exchange-service-create-request-public-peering-connection-additional-properties (JSON)
      --exchange-service-create-request-public-peering-connection-uuid string                    connection id
      --exchange-service-create-request-routing-protocol-additional-properties string            exchange-service-create-request-routing-protocol-additional-properties (JSON)
      --exchange-service-create-request-routing-protocol-bgp-ipv4 string                         exchange-service-create-request-routing-protocol-bgp-ipv4 (JSON)
      --exchange-service-create-request-routing-protocol-bgp-ipv6 string                         exchange-service-create-request-routing-protocol-bgp-ipv6 (JSON)
      --exchange-service-create-request-routing-protocol-customer-asn int                        Customer Autonomous System Number (ASN)
      --exchange-service-create-request-routing-protocol-mac-address string                      MAC address of the customer interface
      --exchange-service-create-request-type string                                              exchange-service-create-request-type
      --request string                                                                           JSON payload for additional optional fields not exposed as flags
```

## create-exchange-service-action

Create Internet Exchange Service Action

This API provides capability to perform actions on Internet Exchange Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-exchange-services create-exchange-service-action [flags]
```

**Options**

```
      --exchange-service-action-request-additional-properties string   exchange-service-action-request-additional-properties (JSON)
      --exchange-service-action-request-type string                    exchange-service-action-request-type
      --exchange-service-id string                                     Internet Exchange Service Id (required)
      --request string                                                 JSON payload for additional optional fields not exposed as flags
```

## get-exchange-service-by-id

Get Internet Exchange Service

The API provides capability to get Internet Exchange Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-exchange-services get-exchange-service-by-id [flags]
```

**Options**

```
      --exchange-service-id string   Internet Exchange Service Id (required)
      --request string               JSON payload for request body fields
```

## search-exchange-service

Search Internet Exchange Services

The API provides capability to get list of user's Internet Exchange Service using search criteria, including optional filtering, pagination and sorting

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-exchange-services search-exchange-service [flags]
```

**Options**

```
      --exchange-service-search-request-additional-properties string                         exchange-service-search-request-additional-properties (JSON)
      --exchange-service-search-request-filter-exchange-service-and-expression string        exchange-service-search-request-filter-exchange-service-and-expression (JSON)
      --exchange-service-search-request-filter-exchange-service-or-expression string         exchange-service-search-request-filter-exchange-service-or-expression (JSON)
      --exchange-service-search-request-filter-exchange-service-property-expression string   exchange-service-search-request-filter-exchange-service-property-expression (JSON)
      --exchange-service-search-request-pagination-additional-properties string              exchange-service-search-request-pagination-additional-properties (JSON)
      --exchange-service-search-request-pagination-limit int                                 Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --exchange-service-search-request-pagination-offset int                                Index of the first element.
      --exchange-service-search-request-sort string                                          exchange-service-search-request-sort (JSON array)
      --request string                                                                       JSON payload for additional optional fields not exposed as flags
```

## update-exchange-service-by-id

Update Internet Exchange Service

The API provides capability to update Internet Exchange Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-exchange-services update-exchange-service-by-id [flags]
```

**Options**

```
      --exchange-service-id string                  Internet Exchange Service Id (required)
      --exchange-service-replace-operation string   exchange-service-replace-operation field (JSON or string)
      --request string                              JSON payload for additional optional fields not exposed as flags
```
