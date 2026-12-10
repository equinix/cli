## equinix networkedge acl-template delete-device-acl-by-uuid

Delete ACL template By Uuid

### Synopsis

Deletes an ACL template. You must provide the unique Id of the ACL template as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template delete-device-acl-by-uuid [flags]
```

### Options

```
      --account-ucm-id string   account-ucm-id field
  -h, --help[=true|false]       help for delete-device-acl-by-uuid
      --request string          JSON payload for additional optional fields not exposed as flags
      --uuid string             Unique ID of an ACL template (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge acl-template](equinix_networkedge_acl-template.md)	 - Manage acl-template resources

