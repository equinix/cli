## equinix access v1-permission-set list-permission-sets

List Permission Sets

### Synopsis

Allows a user to page through all of the permission sets within a project. The project is identifed by the `projectId`. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/listPermissionSets`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set list-permission-sets [flags]
```

### Options

```
  -h, --help[=true|false]   help for list-permission-sets
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-permission-set](equinix_access_v1-permission-set.md)	 - Manage v1-permission-set resources

