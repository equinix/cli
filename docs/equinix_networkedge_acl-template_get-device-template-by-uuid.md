## equinix networkedge acl-template get-device-template-by-uuid

Get ACL Template By Uuid

### Synopsis

Returns details of any existing template. You must provide the unique ID of an existing template as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template get-device-template-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-device-template-by-uuid
      --request string      JSON payload for request body fields
      --uuid string         Unique Id of an ACL template (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge acl-template](equinix_networkedge_acl-template.md)	 - Manage acl-template resources

