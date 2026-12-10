## equinix networkedge device-rma create-device-rma-by-uuid

Trigger Device RMA

### Synopsis

Triggers a request to create an RMA of a device. The payload to create an RMA is different for different vendors. You will need to enter a license to create an RMA.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-rma create-device-rma-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]                                      help for create-device-rma-by-uuid
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string                   request-additional-properties (JSON)
      --request-cloud-init-file-id string                      For a C8KV device, this is the Id of the uploaded bootstrap file. Upload your Cisco bootstrap file by calling Upload File. In the response, you'll get a fileUuid that you can enter here as cloudInitFileId. This field may be required for some vendors.
      --request-license-file-id string                         This is the Id of the uploaded license file. For a CSR1KV SDWAN device, upload your license file by calling Upload License File. In the response, you'll get a fileId that you can enter here as licenseFileId. This field may be required for some vendors.
      --request-token string                                   License token. For a cluster, you will need to provide license tokens for both node0 and node1. To get the exact payload for different vendors, check the Postman script on the API Reference page of online documentation.
      --request-user-public-key-additional-properties string   request-user-public-key-additional-properties (JSON)
      --request-user-public-key-key-name string                Key name. This field may be required for some vendors. The keyName must be an existing keyName associated with an existing keyValue. To set up a new keyName and keyValue pair, call Create Public Key.
      --request-user-public-key-username string                Username.
      --request-vendor-config-activation-key string            Available on VMware Orchestration Portal
      --request-vendor-config-additional-properties string     request-vendor-config-additional-properties (JSON)
      --request-vendor-config-admin-password string            The administrative password of the device. You can use it to log in to the console. This field is not available for all device types. Should be at least 6 characters long and must include an uppercase letter and a number. This field may be required for some vendors.
      --request-vendor-config-controller1 string               For Fortinet devices, this is the System IP address.
      --request-vendor-config-license-key string               License key. Mandatory for some devices.
      --request-vendor-config-license-secret string            License secret (Secret key). Mandatory for some devices.
      --request-vendor-config-panorama-auth-key string         This key supports secure onboarding of the Palo Alto firewall devices. Provide this value to have Panorama integration. Relevant for Palo Alto Self-Configured devices with Internet Access.
      --request-vendor-config-panorama-ip-address string       IP address of the Panorama controller. Provide this value to have Panorama integration. Relevant for Palo Alto Self-Configured devices with Internet Access
      --request-vendor-config-provisioning-key string          Mandatory for Zscaler devices
      --request-vendor-config-site-id string                   Physical location within the Viptela overlay network, such as a branch office, or a campus (relevant only for Cisco SD-WANs)
      --request-vendor-config-system-ip-address string         IP assigned to the router and vSmart controller (relevant only for Cisco SD-WANs)
      --request-version string                                 Any version you want.
      --virtual-device-uuid string                             Unique ID of a device (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-rma](equinix_networkedge_device-rma.md)	 - Manage device-rma resources

