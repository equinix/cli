## equinix networkedge acl-template update-device-templatesby-uuid

Update ACL of Virtual Device

### Synopsis

Updates or removes the details of ACL templates associated with a device. You must provide the unique ID of an existing virtual device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template update-device-templatesby-uuid [flags]
```

### Options

```
      --account-ucm-id string                               account-ucm-id field
      --acl-template-request-acl-details string             An array of ACLs. (JSON array)
      --acl-template-request-additional-properties string   acl-template-request-additional-properties (JSON)
  -h, --help[=true|false]                                   help for update-device-templatesby-uuid
      --request string                                      JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string                          Unique Id of a virtual device. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge acl-template](equinix_networkedge_acl-template.md)	 - Manage acl-template resources

