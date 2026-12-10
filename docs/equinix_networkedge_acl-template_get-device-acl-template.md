## equinix networkedge acl-template get-device-acl-template

Get ACL Templates

### Synopsis

Returns all ACL templates. The ACL templates list the networks that require access to the device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template get-device-acl-template [flags]
```

### Options

```
      --account-ucm-id string   account-ucm-id field
  -h, --help[=true|false]       help for get-device-acl-template
      --limit int               limit field
      --offset int              offset field
      --project-ids string      project-ids field
      --request string          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge acl-template](equinix_networkedge_acl-template.md)	 - Manage acl-template resources

