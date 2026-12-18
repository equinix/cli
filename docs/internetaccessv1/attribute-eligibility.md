# equinix internetaccessv1 attribute-eligibility

Manage attribute-eligibility resources

Commands for managing attribute-eligibility resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-customer-route-configurations](#get-customer-route-configurations) | Customer Route Configuration API Endpoint |
| [get-dedicated-bandwidth-configurations](#get-dedicated-bandwidth-configurations) | Dedicated Bandwidth Attribute Eligibility API Endpoint |
| [get-dedicated-port-default-configurations-page](#get-dedicated-port-default-configurations-page) | Dedicated port default configurations API Endpoint |
| [get-port-configurations](#get-port-configurations) | Dedicated Port Attribute Eligibility API Endpoint |
| [get-routing-configurations](#get-routing-configurations) | Routing Protocol Attribute Eligibility API Endpoint |
| [get-virtual-bandwidth-configurations](#get-virtual-bandwidth-configurations) | Virtual Bandwidth Attribute Eligibility API Endpoint |
| [get-virtual-connection-default-configurations](#get-virtual-connection-default-configurations) | Virtual Connection Default Configuration Attribute Eligibility API Endpoint |

## get-customer-route-configurations

Customer Route Configuration API Endpoint

Get customer route configurations

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 attribute-eligibility get-customer-route-configurations [flags]
```

**Options**

```
      --limit int                      limit field
      --offset int                     offset field
      --request string                 JSON payload for additional optional fields not exposed as flags
      --routing-protocol-type string   routing-protocol-type field
      --type-_ string                  type-_ field
      --use-case string                use-case field
```

## get-dedicated-bandwidth-configurations

Dedicated Bandwidth Attribute Eligibility API Endpoint

Get dedicated bandwidth configurations

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 attribute-eligibility get-dedicated-bandwidth-configurations [flags]
```

**Options**

```
      --billing string                                               billing field
      --connection-aside-access-point-port-physical-port-speed int   connection-aside-access-point-port-physical-port-speed field
      --limit int                                                    limit field
      --offset int                                                   offset field
      --request string                                               JSON payload for additional optional fields not exposed as flags
      --use-case string                                              use-case field
```

## get-dedicated-port-default-configurations-page

Dedicated port default configurations API Endpoint

Get dedicated port default configurations

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 attribute-eligibility get-dedicated-port-default-configurations-page [flags]
```

**Options**

```
      --connection-aside-access-point-location-ibx string   connection-aside-access-point-location-ibx field
      --limit int                                           limit field
      --offset int                                          offset field
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## get-port-configurations

Dedicated Port Attribute Eligibility API Endpoint

Get port configurations

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 attribute-eligibility get-port-configurations [flags]
```

**Options**

```
      --connection-aside-access-point-port-location-ibx string   connection-aside-access-point-port-location-ibx field
      --limit int                                                limit field
      --offset int                                               offset field
      --request string                                           JSON payload for additional optional fields not exposed as flags
      --use-case string                                          use-case field
```

## get-routing-configurations

Routing Protocol Attribute Eligibility API Endpoint

Get routing protocol configurations

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 attribute-eligibility get-routing-configurations [flags]
```

**Options**

```
      --limit int         limit field
      --offset int        offset field
      --request string    JSON payload for additional optional fields not exposed as flags
      --type-_ string     type-_ field
      --use-case string   use-case field
```

## get-virtual-bandwidth-configurations

Virtual Bandwidth Attribute Eligibility API Endpoint

Get virtual bandwidth configurations

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 attribute-eligibility get-virtual-bandwidth-configurations [flags]
```

**Options**

```
      --billing string    billing field
      --limit int         limit field
      --offset int        offset field
      --request string    JSON payload for additional optional fields not exposed as flags
      --use-case string   use-case field
```

## get-virtual-connection-default-configurations

Virtual Connection Default Configuration Attribute Eligibility API Endpoint

Get virtual connection default configurations

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 attribute-eligibility get-virtual-connection-default-configurations [flags]
```

**Options**

```
      --connection-aside-access-point-location-ibx string          connection-aside-access-point-location-ibx field
      --connection-aside-access-point-location-metro-code string   connection-aside-access-point-location-metro-code field
      --limit int                                                  limit field
      --offset int                                                 offset field
      --request string                                             JSON payload for additional optional fields not exposed as flags
```
