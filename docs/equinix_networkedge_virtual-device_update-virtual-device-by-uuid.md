## equinix networkedge virtual-device update-virtual-device-by-uuid

Update Virtual Device By Uuid

### Synopsis

Updates certain fields of a virtual device. You can only update the name, term length, status, and notification list of a virtual device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device update-virtual-device-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]                                                                help for update-virtual-device-by-uuid
      --request string                                                                   JSON payload for additional optional fields not exposed as flags
      --uuid string                                                                      Unique Id of a Virtual Device (required)
      --virtual-device-update-request-dto-additional-properties string                   virtual-device-update-request-dto-additional-properties (JSON)
      --virtual-device-update-request-dto-auto-renewal-opt-out[=true|false]              By default, the autoRenewalOptOut field is false. Set it to true if you do not want to automatically renew your terms. Your device will move to a monthly cycle at the expiration of the current terms.
      --virtual-device-update-request-dto-cluster-name string                            Cluster name. This should be a minimum of 3 and a maximum of 50 characters.
      --virtual-device-update-request-dto-core int                                       Use this field to resize your device. When you call this API for device resizing, you cannot change other fields simultaneously.
      --virtual-device-update-request-dto-notifications string                           virtual-device-update-request-dto-notifications (JSON array)
      --virtual-device-update-request-dto-status string                                  virtual-device-update-request-dto-status
      --virtual-device-update-request-dto-term-length string                             Term length in months.
      --virtual-device-update-request-dto-term-length-effective-immediate[=true|false]   By default, this field is true. Set it to false if you want to change the term length at the end of the current term. You cannot downgrade the term length before the end of your current term.
      --virtual-device-update-request-dto-vendor-config-additional-properties string     virtual-device-update-request-dto-vendor-config-additional-properties (JSON)
      --virtual-device-update-request-dto-vendor-config-disable-password[=true|false]    Disable device password.
      --virtual-device-update-request-dto-virtual-device-name string                     Virtual device name. This should be a minimum of 3 and a maximum of 50 characters.
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

