## equinix sts v1-pre-auth generate-sts-token

generate sts token

### Synopsis

An OAuth 2.0 token endpoint supporting RFC 8693 token exchange, used to exchange an OIDC ID token issued by a trusted OIDC provider to a trusted client for an access token that can be used access other Equinix product APIs.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-pre-auth generate-sts-token [flags]
```

### Options

```
      --grant-type string           grant-type field
  -h, --help[=true|false]           help for generate-sts-token
      --request string              JSON payload for additional optional fields not exposed as flags
      --scope string                scope field
      --subject-token string        subject-token field
      --subject-token-type string   subject-token-type field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix sts v1-pre-auth](equinix_sts_v1-pre-auth.md)	 - Manage v1-pre-auth resources

