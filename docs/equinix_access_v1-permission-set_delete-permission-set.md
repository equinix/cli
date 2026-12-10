## equinix access v1-permission-set delete-permission-set

Delete Permission Set

### Synopsis

Allows a user to delete a permission set identified by either the `permissionSetId` or the `permissionSetErn` parameter. The permission set must not be referenced by any other permission sets or access policies in order for it to be deleted. Access to this operation is controlled by the permission set being accessed. The auth token's access policy must allow `action:use/deletePermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set delete-permission-set [flags]
```

### Options

```
  -h, --help[=true|false]                                           help for delete-permission-set
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --permission-set-id-string string                             permission-set-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-permission-set](equinix_access_v1-permission-set.md)	 - Manage v1-permission-set resources

