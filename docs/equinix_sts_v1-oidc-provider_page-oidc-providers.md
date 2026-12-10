## equinix sts v1-oidc-provider page-oidc-providers

List OIDC Providers

### Synopsis

Allows a user to page through all of the OIDC providers which are defined for a root project. The project is identified by the project id or ern provided. Access control is fine-grained, based on the project whose OIDC providers are being listed. The auth token's access policy must allow `action:use/pageOidcProviders`.

Use --request flag to provide optional JSON payload fields.

```
equinix sts v1-oidc-provider page-oidc-providers [flags]
```

### Options

```
  -h, --help[=true|false]                help for page-oidc-providers
      --include-suspended[=true|false]   include-suspended field
      --page-size int                    page-size field
      --page-token string                page-token field
      --project-id string                Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                   JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix sts v1-oidc-provider](equinix_sts_v1-oidc-provider.md)	 - Manage v1-oidc-provider resources

