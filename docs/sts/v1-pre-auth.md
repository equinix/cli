# equinix sts v1-pre-auth

Manage v1-pre-auth resources

Commands for managing v1-pre-auth resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [generate-sts-token](#generate-sts-token) | generate sts token |
| [get-jwks](#get-jwks) | Get JSON Web Key Set |
| [get-open-id-configuration](#get-open-id-configuration) | Get Well-Known OpenID Configuration |
| [list-access-policies-granted](#list-access-policies-granted) | List Access Policies Granted |

## generate-sts-token

generate sts token

An OAuth 2.0 token endpoint supporting RFC 8693 token exchange, used to exchange an OIDC ID token issued by a trusted OIDC provider to a trusted client for an access token that can be used access other Equinix product APIs.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-pre-auth generate-sts-token [flags]
```

**Options**

```
      --grant-type string           grant-type field
      --request string              JSON payload for additional optional fields not exposed as flags
      --scope string                scope field
      --subject-token string        subject-token field
      --subject-token-type string   subject-token-type field
```

## get-jwks

Get JSON Web Key Set

Returns the JSON Web Key Set used to verify tokens issued by this service.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-pre-auth get-jwks [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

## get-open-id-configuration

Get Well-Known OpenID Configuration

Returns the OpenID Connect discovery document for this service.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-pre-auth get-open-id-configuration [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

## list-access-policies-granted

List Access Policies Granted

Lists the access policies granted to the subject identified by the given token within a project.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-pre-auth list-access-policies-granted [flags]
```

**Options**

```
      --list-policies-granted-input-page-size int               When paging through results, this is an integer indicating the maximum number of results to return. Note, it is   possible for fewer results to be returned even when the end of the result set has not been reached.
      --list-policies-granted-input-page-token string           When paging through results, the PageToken is an opaque indicator that identifies a page.
      --list-policies-granted-input-project-id string           Globally unique identifier of a project.
      --list-policies-granted-input-subject-token string        An ID or access token indicating the subject to list granted access policies for
      --list-policies-granted-input-subject-token-type string   list-policies-granted-input-subject-token-type
      --request string                                          JSON payload for additional optional fields not exposed as flags
```
