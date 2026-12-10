## equinix sts v1-oidc-provider create-oidc-provider

Create OIDC Provider

### Synopsis

Allows a user to register a new OIDC provider for a root project. The OIDC provider is registered in the project which owns the access policy being used. The `idpPrefix` is used to create a unique `idpId` for this usage of the OIDC provider within the root project. The `idpPrefix` cannot be the same as any existing, suspended or non-suspended, OIDC provider records for this root project. This operation creates a trust relationship between the root project and the OIDC provider such that identity tokens from the OIDC provider will be accepted for token exchange. Access control is fine-grained, based on the project in which an OIDC provider is being created. The auth token's access policy must allow `action:use/createOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider create-oidc-provider [flags]
```

### Options

```
      --create-oidc-provider-body-group-membership-claim string   Name of the claim in the ID tokens provided by this OIDC issuer whose value the STS should interpret as containing a user's group memberships, for authorization purposes. The value of the group membership claim in an ID token must be an array of strings, where each string is a unique, non-reassignable identifier for a group. When this property is not set, the STS does not interpret any claim from this provider as a group membership claim.
      --create-oidc-provider-body-idp-prefix string               create-oidc-provider-body-idp-prefix
      --create-oidc-provider-body-issuer-location string          The OIDC issuer location URL.
      --create-oidc-provider-body-name string                     A human-friendly name for the identity provider.
      --create-oidc-provider-body-trusted-client-ids aud          List of OAuth 2.0 client ids for this provider that are permitted to exchange ID tokens for access tokens. The value of the aud claim in an ID token is checked against this list during token exchange. (JSON array)
  -h, --help[=true|false]                                         help for create-oidc-provider
      --project-id string                                         Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                            JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix sts v1-oidc-provider](equinix_sts_v1-oidc-provider.md)	 - Manage v1-oidc-provider resources

