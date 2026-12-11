## equinix networkedge acl-template get-device-templates-by-uuid

Get ACL of Virtual Device

### Synopsis

Returns the details of ACL templates associated with a device. You must provide the unique ID of an existing virtual device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template get-device-templates-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]            help for get-device-templates-by-uuid
      --request string               JSON payload for request body fields
      --virtual-device-uuid string   Unique Id of a virtual device. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge acl-template](equinix_networkedge_acl-template.md)	 - Manage acl-template resources

