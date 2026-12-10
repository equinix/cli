## equinix access v1-role-assignment get-role-assignment

Get Role Assignment

### Synopsis

Get a RoleAssignment by its id. For an Access Policy token, the RoleAssignment's assignmentScope must be at or below the project (if given, otherwise the project that owns the Access Policy) For a Role Assignment token, the RoleAssignment must be visible by the user and the project args are unsupported. The auth token's access policy must allow `action:use/getRoleAssignment`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment get-role-assignment [flags]
```

### Options

```
  -h, --help[=true|false]           help for get-role-assignment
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

