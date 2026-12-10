## equinix getprojects project get-all-projects

To retrieve projects of a root organization

### Synopsis

To get projects associated to a root organization based on the user permissions

Use --request flag to provide optional JSON payload fields.

```
equinix getprojects project get-all-projects [flags]
```

### Options

```
  -h, --help[=true|false]                  help for get-all-projects
      --include-inbox[=true|false]         include-inbox field
      --include-permissions[=true|false]   include-permissions field
      --limit int                          limit field
      --offset int                         offset field
      --request string                     JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix getprojects project](equinix_getprojects_project.md)	 - Manage project resources

