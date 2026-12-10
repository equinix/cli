## equinix sts v1-oidc-provider patch-oidc-provider

Patch OIDC Provider

### Synopsis

Modify specific property values of an OIDCProvider, leaving the rest with their current values. Optional properties (e.g. groupMembershipClaims) may be unset by assigning them the value `{"$unset": true}`. Access control is fine-grained, based on the project containing the OIDC provider being updated. The auth token's access policy must allow `action:use/patchOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider patch-oidc-provider [flags]
```

### Options

```
  -h, --help[=true|false]                                                                                               help for patch-oidc-provider
      --idp-id string                                                                                                   Uniquely identifies a trusted Identity Provider within a root project. Callers may URL encode this value. (required)
      --patch-oidc-provider-body-additional-properties string                                                           patch-oidc-provider-body-additional-properties (JSON)
      --patch-oidc-provider-body-group-membership-claim-patch-oidc-provider-body-group-membership-claim-one-of string   patch-oidc-provider-body-group-membership-claim-patch-oidc-provider-body-group-membership-claim-one-of (JSON)
      --patch-oidc-provider-body-group-membership-claim-string string                                                   patch-oidc-provider-body-group-membership-claim-string
      --patch-oidc-provider-body-last-rev string                                                                        An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --patch-oidc-provider-body-name string                                                                            A human-friendly name for the identity provider.
      --patch-oidc-provider-body-trusted-client-ids aud                                                                 List of OAuth 2.0 client ids for this provider that are permitted to exchange ID tokens for access tokens. The value of the aud claim in an ID token is checked against this list during token exchange. (JSON array)
      --project-id string                                                                                               Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                                                                                  JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix sts v1-oidc-provider](equinix_sts_v1-oidc-provider.md)	 - Manage v1-oidc-provider resources

