## equinix access v1-role-assignment delete-role-assignment

Delete Role Assignment

### Synopsis

Delete an existing RoleAssignment, thereby removing the permissions granted to the principal by the given Role. The auth token's access policy must allow `action:use/deleteRoleAssignment`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment delete-role-assignment [flags]
```

### Options

```
  -h, --help[=true|false]           help for delete-role-assignment
      --request string              JSON payload for request body fields
      --role-assignment-id string   Uniquely identifies an access policy within a project. Callers may URL encode this value. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-role-assignment](equinix_access_v1-role-assignment.md)	 - Manage v1-role-assignment resources

