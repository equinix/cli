# equinix accesstoken oauth2-token

Manage oauth2-token resources

Commands for managing oauth2-token resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-oauth2-access-token](#get-oauth2-access-token) | Execute get-oauth2-access-token operation |
| [refresh-oauth2-access-token](#refresh-oauth2-access-token) | Execute refresh-oauth2-access-token operation |

## get-oauth2-access-token

Execute get-oauth2-access-token operation

Execute the get-oauth2-access-token operation on this service.

Use --request flag to provide a JSON payload for the request body.
Example: --request '{"field":"value"}'

The command accepts parameters based on the SDK method signature.

```
equinix accesstoken oauth2-token get-oauth2-access-token [flags]
```

**Options**

```
      --payload-additional-properties string   payload-additional-properties (JSON)
      --payload-client_id string               API Consumer Key available under \"My Apps\" in developer portal
      --payload-client_secret string           API Consumer secret available under \"My Apps\" in developer portal
      --payload-grant_type string              The OAuth2 grant type used for authorization. Supported values are \"password\" & \"client_credentials\". user_name and password is not considered in case this value is \"client_credentials\". If the grant_type is not passed, by default it would consider \"password\" type in which user_name and password is required. Note that the password grant type is deprecated. Recommended to use grant_type of 'client_credentials' instead.
      --payload-password_encoding string       For enhanced security, you may encrypt the password value while requesting for an access_token. Currently only \"md5-b64\" hashing is supported. Any other value would treat password value as raw string
      --payload-user_name string               Deprecated - The Equinix username used to access portals
      --payload-user_password string           Deprecated - The Equinix user password used to access portals
      --request string                         JSON payload for additional optional fields not exposed as flags
```

## refresh-oauth2-access-token

Execute refresh-oauth2-access-token operation

Execute the refresh-oauth2-access-token operation on this service.

Use --request flag to provide a JSON payload for the request body.
Example: --request '{"field":"value"}'

The command accepts parameters based on the SDK method signature.

```
equinix accesstoken oauth2-token refresh-oauth2-access-token [flags]
```

**Options**

```
      --payload-additional-properties string   payload-additional-properties (JSON)
      --payload-client_id string               API Consumer Key available under \"My Apps\" in developer portal
      --payload-client_secret string           API Consumer secret available under \"My Apps\" in developer portal
      --payload-refresh_token string           The OAuth2 refresh_token retrieved from the previous successful Access Token API call
      --request string                         JSON payload for additional optional fields not exposed as flags
```
