## equinix sts v1-oidc-provider delete-oidc-provider

Delete OIDC Provider

### Synopsis

Allows a user to permanently remove the trust relationship for an OIDC provider in a root project. This operation cannot be reversed. This operation causes the `idpId` of the OIDC provider to be permanently disabled for this root project. Even if `createOidcProvider` is used to register the same OIDC provider again it will be assigned a unique `idpId` within the root project. This operation applies for the project which owns the access policy being used. Access control is fine-grained based on the project which contains the OIDC provider. The auth token's access policy must allow `action:use/deleteOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider delete-oidc-provider [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete-oidc-provider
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

