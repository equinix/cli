## equinix fabric internet-exchange-services create-exchange-service

Create Internet Exchange Service

### Synopsis

This API provides capability to create Internet Exchange Service

Use --request flag to provide optional JSON payload fields.

```
equinix fabric internet-exchange-services create-exchange-service [flags]
```

### Options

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
  -h, --help[=true|false]                                                                        help for create-exchange-service
      --request string                                                                           JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric internet-exchange-services](equinix_fabric_internet-exchange-services.md)	 - Manage internet-exchange-services resources

