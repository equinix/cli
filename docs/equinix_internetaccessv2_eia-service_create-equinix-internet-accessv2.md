## equinix internetaccessv2 eia-service create-equinix-internet-accessv2

Creates Equinix Internet Access Service

### Synopsis

By passing in the appropriate options, you can create Equinix Internet Access Service product. The entire request either succeeds or fails. In case of failure all the changes in the system are rolled back, so the system gets back to its stated before submitting the request

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv2 eia-service create-equinix-internet-accessv2 [flags]
```

### Options

```
  -h, --help[=true|false]                                                                help for create-equinix-internet-accessv2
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

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv2 eia-service](equinix_internetaccessv2_eia-service.md)	 - Manage eia-service resources

