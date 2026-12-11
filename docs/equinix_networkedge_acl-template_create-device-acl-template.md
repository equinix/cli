## equinix networkedge acl-template create-device-acl-template

Create ACL Template

### Synopsis

Creates ACL templates. You can find the unique ID of the ACL template in the location header.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge acl-template create-device-acl-template [flags]
```

### Options

```
      --account-ucm-id string                               account-ucm-id field
      --acl-template-request-additional-properties string   acl-template-request-additional-properties (JSON)
      --acl-template-request-description string             The ACL template description.
      --acl-template-request-inbound-rules string           An array of inbound rules. (JSON array)
      --acl-template-request-name string                    The ACL template name.
      --acl-template-request-project-id string              Customer project Id. Check your projectId under Resource Management on Equinix Portal. You should have access to a project to see or create assets under it. Equinix will assign a projectId if you do not provide one.
  -h, --help[=true|false]                                   help for create-device-acl-template
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge acl-template](equinix_networkedge_acl-template.md)	 - Manage acl-template resources

