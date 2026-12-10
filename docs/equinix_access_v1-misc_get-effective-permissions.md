## equinix access v1-misc get-effective-permissions

Get Effective Permissions

### Synopsis

Returns a unified representation of the caller's permissions for a given service, based on the supplied access token. A user in possession of a valid access token is always authorized to perform this operation. There is no corresponding action id, because permission to perform the operation does not depend on the role assignments or access policy of the caller. Permissions are always returned in the context of a specific project. When a project id is not supplied, permissions are returned for the project containing access policy in the access token's scope. When the access token is not associated with an access policy, a project id must be specified. The auth token's access policy must allow `action:use/getEffectivePermissions`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc get-effective-permissions [flags]
```

### Options

```
  -h, --help[=true|false]    help for get-effective-permissions
      --project-ern string   project-ern field
      --project-id string    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string       JSON payload for additional optional fields not exposed as flags
      --service-id string    service-id field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-misc](equinix_access_v1-misc.md)	 - Manage v1-misc resources

