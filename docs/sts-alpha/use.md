# equinix sts-alpha use

Manage use resources

Commands for managing use resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [use-token-post](#use-token-post) | Method for UseTokenPost |

## use-token-post

Method for UseTokenPost

An OAuth 2.0 token endpoint supporting RFC 8693 token exchange, used to exchange an OIDC ID token issued by a trusted OIDC provider to a trusted client for an access token that can be used access other Equinix product APIs.

Use --request flag to provide optional JSON payload fields.

```
equinix sts-alpha use use-token-post [flags]
```

**Options**

```
      --grant-type string           grant-type field
      --request string              JSON payload for additional optional fields not exposed as flags
      --scope string                scope field
      --subject-token string        subject-token field
      --subject-token-type string   subject-token-type field
```
