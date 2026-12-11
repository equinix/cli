## equinix access v1-role-assignment list-role-assignments

List Role Assignments

### Synopsis

Get a page of all the RoleAssignments for the given assignment scope. The auth token's access policy must allow `action:use/listRoleAssignments`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment list-role-assignments [flags]
```

### Options

```
      --assignment-scope-id string     assignment-scope-id field
      --assignment-scope-type string   assignment-scope-type field
  -h, --help[=true|false]              help for list-role-assignments
      --page-size int                  page-size field
      --page-token string              page-token field
      --request string                 JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-role-assignment](equinix_access_v1-role-assignment.md)	 - Manage v1-role-assignment resources

