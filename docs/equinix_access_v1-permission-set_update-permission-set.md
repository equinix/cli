## equinix access v1-permission-set update-permission-set

Update Permission Set

### Synopsis

Allows a user to update the definition of a permission set identified by the `permissionSetId`. The permission set is updated in the project identified by `projectId`. It is possible that some of the objects referenced by the updated permission set no longer exist or are no longer accessible. Such cases will produce an error unless the `allowBadRefs` parameter is set to "existing". Setting this parameter allows users to update permission sets even if something unrelated to their update has changed since the permission set was created. Using this flag allows urgent permission set changes to be made without requiring the caller to address issues outside of their immediate concrent. Access to this operation is controlled by the permission set being accessed. The auth token's access policy must allow `action:use/updatePermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set update-permission-set [flags]
```

### Options

```
  -h, --help[=true|false]                                           help for update-permission-set
      --permission-set-id-string string                             permission-set-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --update-permission-set-body-allow-bad-refs string            update-permission-set-body-allow-bad-refs
      --update-permission-set-body-description string               update-permission-set-body-description
      --update-permission-set-body-intersect intersect              Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --update-permission-set-body-last-rev string                  An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --update-permission-set-body-permissions string               A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --update-permission-set-body-subtract subtract                Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --update-permission-set-body-tags string                      Additional user-controlled data about this resource. (JSON)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-permission-set](equinix_access_v1-permission-set.md)	 - Manage v1-permission-set resources

