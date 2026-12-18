# equinix sts v1-oidc-provider

Manage v1-oidc-provider resources

Commands for managing v1-oidc-provider resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-oidc-provider](#create-oidc-provider) | Create OIDC Provider |
| [delete-oidc-provider](#delete-oidc-provider) | Delete OIDC Provider |
| [page-oidc-providers](#page-oidc-providers) | List OIDC Providers |
| [patch-oidc-provider](#patch-oidc-provider) | Patch OIDC Provider |
| [resume-oidc-provider](#resume-oidc-provider) | Resume OIDC Provider |
| [suspend-oidc-provider](#suspend-oidc-provider) | Suspend OIDC Provider |

## create-oidc-provider

Create OIDC Provider

Allows a user to register a new OIDC provider for a root project. The OIDC provider is registered in the project which owns the access policy being used. The `idpPrefix` is used to create a unique `idpId` for this usage of the OIDC provider within the root project. The `idpPrefix` cannot be the same as any existing, suspended or non-suspended, OIDC provider records for this root project. This operation creates a trust relationship between the root project and the OIDC provider such that identity tokens from the OIDC provider will be accepted for token exchange. Access control is fine-grained, based on the project in which an OIDC provider is being created. The auth token's access policy must allow `action:use/createOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider create-oidc-provider [flags]
```

**Options**

```
      --create-oidc-provider-body-group-membership-claim string   Name of the claim in the ID tokens provided by this OIDC issuer whose value the STS should interpret as containing a user's group memberships, for authorization purposes. The value of the group membership claim in an ID token must be an array of strings, where each string is a unique, non-reassignable identifier for a group. When this property is not set, the STS does not interpret any claim from this provider as a group membership claim.
      --create-oidc-provider-body-idp-prefix string               create-oidc-provider-body-idp-prefix
      --create-oidc-provider-body-issuer-location string          The OIDC issuer location URL.
      --create-oidc-provider-body-name string                     A human-friendly name for the identity provider.
      --create-oidc-provider-body-trusted-client-ids aud          List of OAuth 2.0 client ids for this provider that are permitted to exchange ID tokens for access tokens. The value of the aud claim in an ID token is checked against this list during token exchange. (JSON array)
      --project-id string                                         Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                            JSON payload for additional optional fields not exposed as flags
```

## delete-oidc-provider

Delete OIDC Provider

Allows a user to permanently remove the trust relationship for an OIDC provider in a root project. This operation cannot be reversed. This operation causes the `idpId` of the OIDC provider to be permanently disabled for this root project. Even if `createOidcProvider` is used to register the same OIDC provider again it will be assigned a unique `idpId` within the root project. This operation applies for the project which owns the access policy being used. Access control is fine-grained based on the project which contains the OIDC provider. The auth token's access policy must allow `action:use/deleteOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider delete-oidc-provider [flags]
```

**Options**

```
      --idp-id string       Uniquely identifies a trusted Identity Provider within a root project. Callers may URL encode this value. (required)
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for request body fields
```

## page-oidc-providers

List OIDC Providers

Allows a user to page through all of the OIDC providers which are defined for a root project. The project is identified by the project id or ern provided. Access control is fine-grained, based on the project whose OIDC providers are being listed. The auth token's access policy must allow `action:use/pageOidcProviders`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider page-oidc-providers [flags]
```

**Options**

```
      --include-suspended[=true|false]   include-suspended field
      --page-size int                    page-size field
      --page-token string                page-token field
      --project-id string                Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                   JSON payload for additional optional fields not exposed as flags
```

## patch-oidc-provider

Patch OIDC Provider

Modify specific property values of an OIDCProvider, leaving the rest with their current values. Optional properties (e.g. groupMembershipClaims) may be unset by assigning them the value `{"$unset": true}`. Access control is fine-grained, based on the project containing the OIDC provider being updated. The auth token's access policy must allow `action:use/patchOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider patch-oidc-provider [flags]
```

**Options**

```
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

## resume-oidc-provider

Resume OIDC Provider

Allows a user to restore the trust relationship for an OIDC provider in a root project. This operation applies for the project which owns the access policy being used. Access control is fine-grained based on the project which contains the OIDC provider. The auth token's access policy must allow `action:use/resumeOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider resume-oidc-provider [flags]
```

**Options**

```
      --idp-id string       Uniquely identifies a trusted Identity Provider within a root project. Callers may URL encode this value. (required)
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for request body fields
```

## suspend-oidc-provider

Suspend OIDC Provider

Allows a user to indicate that an OIDC provider is no longer trusted in a root project. This operation applies for the project which owns the access policy being used. This operation can be reversed via `resumeOidcProvider`. This operation provides a reversible way to turn off token exchange for identity tokens from an OIDC provider. Access control is fine-grained based on the project which contains the OIDC provider. The auth token's access policy must allow `action:use/suspendOidcProvider`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider suspend-oidc-provider [flags]
```

**Options**

```
      --idp-id string       Uniquely identifies a trusted Identity Provider within a root project. Callers may URL encode this value. (required)
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for request body fields
```
