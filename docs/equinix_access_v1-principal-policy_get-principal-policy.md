## equinix access v1-principal-policy get-principal-policy

Get Principal Policy

### Synopsis

Retrieves a principal policy in a project by user principal. Access to this operation is controlled at the project level. Returns nil if the policy is disabled. The auth token's access policy must allow `action:use/getPrincipalPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy get-principal-policy [flags]
```

### Options

```
  -h, --help[=true|false]       help for get-principal-policy
      --project-id string       Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string          JSON payload for request body fields
      --user-principal string   Globally unique string identifier for a principal formatted like \"principal:...\". Callers may URL encode this value. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-principal-policy](equinix_access_v1-principal-policy.md)	 - Manage v1-principal-policy resources

