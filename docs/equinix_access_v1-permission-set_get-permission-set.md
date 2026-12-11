## equinix access v1-permission-set get-permission-set

Get Permission Set

### Synopsis

Allows a user to retrieve the definition of a permission set identified by `permissionSetId`. The permission set is retrieved from the project identified by `projectId`. Access to this operation is controlled by the permission set being accessed. The auth token's access policy must allow `action:use/getPermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set get-permission-set [flags]
```

### Options

```
  -h, --help[=true|false]                                                                       help for get-permission-set
      --permission-set-id-get-permission-set-permission-set-id-parameter-one-of-string string   permission-set-id-get-permission-set-permission-set-id-parameter-one-of-string
      --permission-set-id-string string                                                         permission-set-id-string
      --project-id-list-grants-project-id-parameter-one-of string                               project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                                project-id-string
      --request string                                                                          JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-permission-set](equinix_access_v1-permission-set.md)	 - Manage v1-permission-set resources

