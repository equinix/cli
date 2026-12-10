## equinix sts v1-oidc-provider suspend-oidc-provider

Suspend OIDC Provider

### Synopsis

Allows a user to indicate that an OIDC provider is no longer trusted in a root project. This operation applies for the project which owns the access policy being used. This operation can be reversed via `resumeOidcProvider`. This operation provides a reversible way to turn off token exchange for identity tokens from an OIDC provider. Access control is fine-grained based on the project which contains the OIDC provider. The auth token's access policy must allow `action:use/suspendOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider suspend-oidc-provider [flags]
```

### Options

```
  -h, --help[=true|false]   help for suspend-oidc-provider
      --idp-id string       Uniquely identifies a trusted Identity Provider within a root project. Callers may URL encode this value. (required)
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

* [equinix sts v1-oidc-provider](equinix_sts_v1-oidc-provider.md)	 - Manage v1-oidc-provider resources

