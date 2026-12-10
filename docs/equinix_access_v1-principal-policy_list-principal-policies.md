## equinix access v1-principal-policy list-principal-policies

List Principal Policies

### Synopsis

Allows an admin to list principal policies in a project with pagination. Access to this operation is controlled by the project. Includes disabled policies so admins can re-enable them. The auth token's access policy must allow `action:use/listPrincipalPolicies`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy list-principal-policies [flags]
```

### Options

```
  -h, --help[=true|false]   help for list-principal-policies
      --page-size int       page-size field
      --page-token string   page-token field
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-principal-policy](equinix_access_v1-principal-policy.md)	 - Manage v1-principal-policy resources

