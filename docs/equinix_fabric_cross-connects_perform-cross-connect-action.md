## equinix fabric cross-connects perform-cross-connect-action

Cross Connect Actions

### Synopsis

The API provides capability to perform an action on a Cross Connect that is in the PENDING_ACTION state. The applicable action types are listed in the allowedActions of the Cross Connect.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects perform-cross-connect-action [flags]
```

### Options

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
  -h, --help[=true|false]                                                              help for perform-cross-connect-action
      --request string                                                                 JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric cross-connects](equinix_fabric_cross-connects.md)	 - Manage cross-connects resources

