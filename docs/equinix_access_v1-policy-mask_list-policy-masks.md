## equinix access v1-policy-mask list-policy-masks

List Policy Masks

### Synopsis

Allows a user to list project-scoped policy masks with pagination. Authorization is checked against the project. The auth token's access policy must allow `action:use/listPolicyMasks`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask list-policy-masks [flags]
```

### Options

```
  -h, --help[=true|false]   help for list-policy-masks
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

* [equinix access v1-policy-mask](equinix_access_v1-policy-mask.md)	 - Manage v1-policy-mask resources

