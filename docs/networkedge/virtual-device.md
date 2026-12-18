# equinix networkedge virtual-device

Manage virtual-device resources

Commands for managing virtual-device resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-device-reload-by-uuid](#create-device-reload-by-uuid) | Trigger Virtual Device Soft Reboot |
| [create-virtual-device](#create-virtual-device) | Create Virtual Device |
| [create-virtual-device-by-uuid](#create-virtual-device-by-uuid) | Update Device Draft |
| [delete-virtual-device-by-uuid](#delete-virtual-device-by-uuid) | Delete Virtual Device By Uuid |
| [get-device-reload-by-uuid](#get-device-reload-by-uuid) | List Device Reload History By Uuid |
| [get-device-upgrade-by-uuid](#get-device-upgrade-by-uuid) | Get Device Upgrade History |
| [get-interface-statistics-by-uuid](#get-interface-statistics-by-uuid) | Get Interface Statistics |
| [get-virtual-device-by-uuid](#get-virtual-device-by-uuid) | Get Virtual Device By Uuid |
| [get-virtual-device-interfaces-by-uuid](#get-virtual-device-interfaces-by-uuid) | Get Device Interfaces |
| [get-virtual-devices](#get-virtual-devices) | Get Virtual Devices |
| [ping-device-by-uuid](#ping-device-by-uuid) | Ping Virtual Device |
| [update-additional-bandwidth-by-uuid](#update-additional-bandwidth-by-uuid) | Update Additional Bandwidth of Virtual Device |
| [update-virtual-device-by-uuid](#update-virtual-device-by-uuid) | Update Virtual Device By Uuid |

## create-device-reload-by-uuid

Trigger Virtual Device Soft Reboot

Triggers the soft reboot of a device. Please send the unique Id of the device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device create-device-reload-by-uuid [flags]
```

**Options**

```
      --request string               JSON payload for request body fields
      --virtual-device-uuid string   Unique ID of a virtual device. (required)
```

## create-virtual-device

Create Virtual Device

Creates a virtual device. Sub-customers cannot choose the subscription licensing option. To create a device, you must accept the Order Terms. Call Get Order Terms to review the details. If you are creating an Equinix-Configured device, read your vendor's terms by calling Get Vendor Terms.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device create-virtual-device [flags]
```

**Options**

```
      --draft[=true|false]                                                  draft field
      --draft-uuid string                                                   draft-uuid field
      --request string                                                      JSON payload for additional optional fields not exposed as flags
      --virtual-device-account-number string                                Account number. Either an account number or accountReferenceId is required.
      --virtual-device-account-reference-id string                          AccountReferenceId. This is a temporary ID that can be used to create a device when the account status is still pending, not active. Either an account number or accountReferenceId is required.
      --virtual-device-acl-details string                                   An array of ACLs (JSON array)
      --virtual-device-additional-bandwidth int                             Secondary additional bandwidth to be configured (in Mbps for HA). Default bandwidth provided is 15 Mbps.
      --virtual-device-additional-properties string                         virtual-device-additional-properties (JSON)
      --virtual-device-agree-order-terms[=true|false]                       To create a device, you must accept the order terms. Call Get Order Terms to review the details. If you are creating an Equinix-Configured device, read your vendor's terms by calling Get Vendor Terms.
      --virtual-device-channel-partner string                               The name of the channel partner.
      --virtual-device-cloud-init-file-id string                            The Id of a previously uploaded license or cloud_init file.
      --virtual-device-cluster-details-additional-properties string         virtual-device-cluster-details-additional-properties (JSON)
      --virtual-device-cluster-details-cluster-name string                  The cluster name.
      --virtual-device-cluster-details-cluster-node-details string          virtual-device-cluster-details-cluster-node-details (JSON)
      --virtual-device-connectivity string                                  virtual-device-connectivity
      --virtual-device-core int                                             The desired number of cores.
      --virtual-device-day0-text-file-id string                             Some devices require a day0TextFileId. Upload your license file by calling Upload File API. You'll get a fileUuid in the response. You can enter the value in the day0TextFileId field of the create payload to create a virtual device. Check the payloads of individual devices (provided as Postman Scripts on our API doc site) for details.
      --virtual-device-device-management-type string                        virtual-device-device-management-type
      --virtual-device-device-type-code string                              virtual-device-device-type-code
      --virtual-device-diverse-from-device-uuid string                      Unique ID of an existing device. Use this field to let Equinix know if you want  your new device to be in a different location from any existing virtual device. This field is only meaningful for single devices.
      --virtual-device-host-name-prefix string                              Host name prefix for identification. Only a-z, A-Z, 0-9, and hyphen(-) are allowed. It should start with a letter and end with a letter or digit. The length should be between 2-30 characters. Exceptions - FTDv 2-14 characters; Aruba 2-24 characters.
      --virtual-device-interface-count int                                  The desired number of interfaces.
      --virtual-device-ip-type string                                       virtual-device-ip-type
      --virtual-device-license-category string                              This field will be deprecated in the future.
      --virtual-device-license-file-id string                               For Juniper devices you need to provide a licenseFileId if you want to BYOL (Bring Your Own License). You get a licenseFileId when you upload a license file by calling license upload API (Upload a license file before creating a virtual device). For Cisco devices, you do not need to provide a licenseFileId at the time of device creation. Once the device is provisioned, you can get the deviceSerialNo by calling Get virtual device {uuid} API. With the deviceSerialNo you can generate a license file on Cisco site. Afterward, you can upload the license file by calling license upload API (Upload a license file after creating a virtual device).
      --virtual-device-license-mode string                                  virtual-device-license-mode
      --virtual-device-license-token string                                 In case you want to BYOL (Bring Your Own License) for a Palo Alto device, you must provide a license token. This field must have 8 alphanumeric characters.
      --virtual-device-metro-code string                                    Metro code
      --virtual-device-notifications string                                 Email addresses for notification. We need a minimum of 1 and no more than 5 email addresses. (JSON array)
      --virtual-device-order-reference string                               Enter a short name/number to identify this order on the invoice.
      --virtual-device-ordering-contact string                              Username of the ordering contact.
      --virtual-device-package-code string                                  Software package code
      --virtual-device-primary-device-uuid string                           This field is mandatory if you are using this API to add a secondary device to an existing primary device.
      --virtual-device-project-id string                                    Customer project Id. Check your projectId under Resource Management on Equinix Portal. You should have access to a project to see or create assets under it. Equinix will assign a projectId if you do not provide one.
      --virtual-device-purchase-order-number string                         Purchase Order information will be included in your order confirmation email.
      --virtual-device-secondary-account-number string                      Account number
      --virtual-device-secondary-account-reference-id string                Account reference ID
      --virtual-device-secondary-acl-details string                         An array of ACLs (JSON array)
      --virtual-device-secondary-additional-bandwidth int                   Secondary additional bandwidth to be configured (in Mbps for HA). Default bandwidth provided is 15 Mbps.
      --virtual-device-secondary-additional-properties string               virtual-device-secondary-additional-properties (JSON)
      --virtual-device-secondary-cloud-init-file-id string                  The Id of a previously uploaded license or cloud_init file.
      --virtual-device-secondary-day0-text-file-id string                   Some devices require a day0TextFileId. Upload your license file by calling Upload File API. You'll get a fileUuid in the response. You can enter the value in the day0TextFileId field of the create payload to create a virtual device. Check the payloads of individual devices (provided as Postman Scripts on our API doc site) for details.
      --virtual-device-secondary-host-name-prefix string                    Host name prefix for identification. Only a-z, A-Z, 0-9, and hyphen(-) are allowed. It should start with a letter and end with a letter or digit. The length should be between 2-30 characters. Exceptions - FTDv 2-14 characters; Aruba 2-24 characters.
      --virtual-device-secondary-license-file-id string                     License file ID
      --virtual-device-secondary-license-token string                       License token
      --virtual-device-secondary-metro-code string                          Metro code
      --virtual-device-secondary-notifications string                       List of email addresses for notifications (JSON array)
      --virtual-device-secondary-site-id string                             Site ID
      --virtual-device-secondary-smart-license-url string                   License URL. This field is only relevant for Ciso ASAv devices.
      --virtual-device-secondary-ssh-interface-id string                    You may specify any available interface on the device as the sshInterfaceId. This field is only applicable to self-configured devices.
      --virtual-device-secondary-ssh-users string                           List of SSH users (JSON array)
      --virtual-device-secondary-system-ip-address string                   System IP address
      --virtual-device-secondary-vendor-config string                       virtual-device-secondary-vendor-config (JSON)
      --virtual-device-secondary-version string                             You can only choose a version for the secondary device when adding a secondary device to an existing device.
      --virtual-device-secondary-virtual-device-name string                 Virtual Device Name
      --virtual-device-site-id string                                       Site ID.
      --virtual-device-smart-license-url string                             License URL. This field is only relevant for Ciso ASAv devices.
      --virtual-device-ssh-interface-id string                              You may specify any available interface on the device as the sshInterfaceId. This field is only applicable to self-configured devices.
      --virtual-device-ssh-users string                                     An array of sshUsernames and passwords (JSON array)
      --virtual-device-system-ip-address string                             System IP address.
      --virtual-device-termlength string                                    Term length in months.
      --virtual-device-throughput int                                       Numeric throughput. For Cisco8KV self-configured devices, you can choose either numeric or tier throughput options.
      --virtual-device-throughput-unit string                               Throughput unit.
      --virtual-device-tier int                                             Tier throughput. Relevant for Cisco8KV devices. For Cisco8KV self-configured devices, you can choose either numeric or tier throughput options. Possible values - 0, 1, 2, 3. Default - 2
      --virtual-device-user-public-key-additional-properties string         virtual-device-user-public-key-additional-properties (JSON)
      --virtual-device-user-public-key-key-name string                      Key name. This field may be required for some vendors. The keyName must be an existing keyName associated with an existing keyValue. To set up a new keyName and keyValue pair, call Create Public Key.
      --virtual-device-user-public-key-username string                      Username.
      --virtual-device-vendor-config-account-key string                     The account key.
      --virtual-device-vendor-config-account-name string                    The name of account.
      --virtual-device-vendor-config-activation-key string                  Activation key
      --virtual-device-vendor-config-additional-properties string           virtual-device-vendor-config-additional-properties (JSON)
      --virtual-device-vendor-config-admin-password string                  The administrative password of the device. You can use it to log in to the console. This field is not available for all device types. Should be at least 6 characters long and must include an uppercase letter and a number. This field may be required for some vendors.
      --virtual-device-vendor-config-appliance-tag string                   The appliance tag.
      --virtual-device-vendor-config-connect-to-cloud-vision[=true|false]   Whether you want your Arista device to connect to Cloud Vision. Only relevant for Arista devices.
      --virtual-device-vendor-config-controller-fqdn string                 Controller FQDN
      --virtual-device-vendor-config-controller1 string                     For Fortinet devices, this is the System IP address.
      --virtual-device-vendor-config-controller2 string                     Controller 2 IP address
      --virtual-device-vendor-config-cvaas-port string                      Cloud Vision As-a-Service port.
      --virtual-device-vendor-config-cvp-fqdn string                        Fully qualified domain name for Cloud Vision As-a-Service.
      --virtual-device-vendor-config-cvp-ip-address string                  Cloud Vision IP address.
      --virtual-device-vendor-config-cvp-port string                        Cloud Vision port.
      --virtual-device-vendor-config-cvp-token string                       Cloud Vision token.
      --virtual-device-vendor-config-cvp-type string                        virtual-device-vendor-config-cvp-type
      --virtual-device-vendor-config-hostname string                        The host name.
      --virtual-device-vendor-config-license-id string                      License Id. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-license-key string                     License key
      --virtual-device-vendor-config-license-secret string                  License secret
      --virtual-device-vendor-config-local-id string                        Local ID
      --virtual-device-vendor-config-management-type string                 virtual-device-vendor-config-management-type
      --virtual-device-vendor-config-panorama-auth-key string               Provide this field to have Panorama integration. Relevant for Palo Alto Self-Configured devices with Internet Access
      --virtual-device-vendor-config-panorama-ip-address string             Provide this field to have Panorama integration. Relevant for Palo Alto Self-Configured devices with Internet Access
      --virtual-device-vendor-config-private-address string                 Private address. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-private-cidr-mask string               Private CIDR mask. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-private-gateway string                 Private gateway. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-provisioning-key string                Only relevant for Zscaler devices
      --virtual-device-vendor-config-remote-id string                       Remote ID
      --virtual-device-vendor-config-root-password string                   Root password
      --virtual-device-vendor-config-serial-number string                   Serial number
      --virtual-device-vendor-config-site-id string                         Physical location within the Viptela overlay network, such as a branch office, or a campus (relevant only for Cisco SD-WANs)
      --virtual-device-vendor-config-system-ip-address string               IP assigned to the router and vSmart controller (relevant only for Cisco SD-WANs)
      --virtual-device-vendor-config-user-name string                       This field is rel
      --virtual-device-version string                                       Version.
      --virtual-device-virtual-device-name string                           Virtual device name for identification. This should be minimum 3 and maximum 50 characters long.
```

## create-virtual-device-by-uuid

Update Device Draft

This API is for updating a virtual device draft <br/>and does not support device update as of now.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device create-virtual-device-by-uuid [flags]
```

**Options**

```
      --draft[=true|false]                                                  draft field
      --request string                                                      JSON payload for additional optional fields not exposed as flags
      --uuid string                                                         Unique Id of a Virtual Device (required)
      --virtual-device-account-number string                                Account number. Either an account number or accountReferenceId is required.
      --virtual-device-account-reference-id string                          AccountReferenceId. This is a temporary ID that can be used to create a device when the account status is still pending, not active. Either an account number or accountReferenceId is required.
      --virtual-device-acl-details string                                   An array of ACLs (JSON array)
      --virtual-device-additional-bandwidth int                             Secondary additional bandwidth to be configured (in Mbps for HA). Default bandwidth provided is 15 Mbps.
      --virtual-device-additional-properties string                         virtual-device-additional-properties (JSON)
      --virtual-device-agree-order-terms[=true|false]                       To create a device, you must accept the order terms. Call Get Order Terms to review the details. If you are creating an Equinix-Configured device, read your vendor's terms by calling Get Vendor Terms.
      --virtual-device-channel-partner string                               The name of the channel partner.
      --virtual-device-cloud-init-file-id string                            The Id of a previously uploaded license or cloud_init file.
      --virtual-device-cluster-details-additional-properties string         virtual-device-cluster-details-additional-properties (JSON)
      --virtual-device-cluster-details-cluster-name string                  The cluster name.
      --virtual-device-cluster-details-cluster-node-details string          virtual-device-cluster-details-cluster-node-details (JSON)
      --virtual-device-connectivity string                                  virtual-device-connectivity
      --virtual-device-core int                                             The desired number of cores.
      --virtual-device-day0-text-file-id string                             Some devices require a day0TextFileId. Upload your license file by calling Upload File API. You'll get a fileUuid in the response. You can enter the value in the day0TextFileId field of the create payload to create a virtual device. Check the payloads of individual devices (provided as Postman Scripts on our API doc site) for details.
      --virtual-device-device-management-type string                        virtual-device-device-management-type
      --virtual-device-device-type-code string                              virtual-device-device-type-code
      --virtual-device-diverse-from-device-uuid string                      Unique ID of an existing device. Use this field to let Equinix know if you want  your new device to be in a different location from any existing virtual device. This field is only meaningful for single devices.
      --virtual-device-host-name-prefix string                              Host name prefix for identification. Only a-z, A-Z, 0-9, and hyphen(-) are allowed. It should start with a letter and end with a letter or digit. The length should be between 2-30 characters. Exceptions - FTDv 2-14 characters; Aruba 2-24 characters.
      --virtual-device-interface-count int                                  The desired number of interfaces.
      --virtual-device-ip-type string                                       virtual-device-ip-type
      --virtual-device-license-category string                              This field will be deprecated in the future.
      --virtual-device-license-file-id string                               For Juniper devices you need to provide a licenseFileId if you want to BYOL (Bring Your Own License). You get a licenseFileId when you upload a license file by calling license upload API (Upload a license file before creating a virtual device). For Cisco devices, you do not need to provide a licenseFileId at the time of device creation. Once the device is provisioned, you can get the deviceSerialNo by calling Get virtual device {uuid} API. With the deviceSerialNo you can generate a license file on Cisco site. Afterward, you can upload the license file by calling license upload API (Upload a license file after creating a virtual device).
      --virtual-device-license-mode string                                  virtual-device-license-mode
      --virtual-device-license-token string                                 In case you want to BYOL (Bring Your Own License) for a Palo Alto device, you must provide a license token. This field must have 8 alphanumeric characters.
      --virtual-device-metro-code string                                    Metro code
      --virtual-device-notifications string                                 Email addresses for notification. We need a minimum of 1 and no more than 5 email addresses. (JSON array)
      --virtual-device-order-reference string                               Enter a short name/number to identify this order on the invoice.
      --virtual-device-ordering-contact string                              Username of the ordering contact.
      --virtual-device-package-code string                                  Software package code
      --virtual-device-primary-device-uuid string                           This field is mandatory if you are using this API to add a secondary device to an existing primary device.
      --virtual-device-project-id string                                    Customer project Id. Check your projectId under Resource Management on Equinix Portal. You should have access to a project to see or create assets under it. Equinix will assign a projectId if you do not provide one.
      --virtual-device-purchase-order-number string                         Purchase Order information will be included in your order confirmation email.
      --virtual-device-secondary-account-number string                      Account number
      --virtual-device-secondary-account-reference-id string                Account reference ID
      --virtual-device-secondary-acl-details string                         An array of ACLs (JSON array)
      --virtual-device-secondary-additional-bandwidth int                   Secondary additional bandwidth to be configured (in Mbps for HA). Default bandwidth provided is 15 Mbps.
      --virtual-device-secondary-additional-properties string               virtual-device-secondary-additional-properties (JSON)
      --virtual-device-secondary-cloud-init-file-id string                  The Id of a previously uploaded license or cloud_init file.
      --virtual-device-secondary-day0-text-file-id string                   Some devices require a day0TextFileId. Upload your license file by calling Upload File API. You'll get a fileUuid in the response. You can enter the value in the day0TextFileId field of the create payload to create a virtual device. Check the payloads of individual devices (provided as Postman Scripts on our API doc site) for details.
      --virtual-device-secondary-host-name-prefix string                    Host name prefix for identification. Only a-z, A-Z, 0-9, and hyphen(-) are allowed. It should start with a letter and end with a letter or digit. The length should be between 2-30 characters. Exceptions - FTDv 2-14 characters; Aruba 2-24 characters.
      --virtual-device-secondary-license-file-id string                     License file ID
      --virtual-device-secondary-license-token string                       License token
      --virtual-device-secondary-metro-code string                          Metro code
      --virtual-device-secondary-notifications string                       List of email addresses for notifications (JSON array)
      --virtual-device-secondary-site-id string                             Site ID
      --virtual-device-secondary-smart-license-url string                   License URL. This field is only relevant for Ciso ASAv devices.
      --virtual-device-secondary-ssh-interface-id string                    You may specify any available interface on the device as the sshInterfaceId. This field is only applicable to self-configured devices.
      --virtual-device-secondary-ssh-users string                           List of SSH users (JSON array)
      --virtual-device-secondary-system-ip-address string                   System IP address
      --virtual-device-secondary-vendor-config string                       virtual-device-secondary-vendor-config (JSON)
      --virtual-device-secondary-version string                             You can only choose a version for the secondary device when adding a secondary device to an existing device.
      --virtual-device-secondary-virtual-device-name string                 Virtual Device Name
      --virtual-device-site-id string                                       Site ID.
      --virtual-device-smart-license-url string                             License URL. This field is only relevant for Ciso ASAv devices.
      --virtual-device-ssh-interface-id string                              You may specify any available interface on the device as the sshInterfaceId. This field is only applicable to self-configured devices.
      --virtual-device-ssh-users string                                     An array of sshUsernames and passwords (JSON array)
      --virtual-device-system-ip-address string                             System IP address.
      --virtual-device-termlength string                                    Term length in months.
      --virtual-device-throughput int                                       Numeric throughput. For Cisco8KV self-configured devices, you can choose either numeric or tier throughput options.
      --virtual-device-throughput-unit string                               Throughput unit.
      --virtual-device-tier int                                             Tier throughput. Relevant for Cisco8KV devices. For Cisco8KV self-configured devices, you can choose either numeric or tier throughput options. Possible values - 0, 1, 2, 3. Default - 2
      --virtual-device-user-public-key-additional-properties string         virtual-device-user-public-key-additional-properties (JSON)
      --virtual-device-user-public-key-key-name string                      Key name. This field may be required for some vendors. The keyName must be an existing keyName associated with an existing keyValue. To set up a new keyName and keyValue pair, call Create Public Key.
      --virtual-device-user-public-key-username string                      Username.
      --virtual-device-vendor-config-account-key string                     The account key.
      --virtual-device-vendor-config-account-name string                    The name of account.
      --virtual-device-vendor-config-activation-key string                  Activation key
      --virtual-device-vendor-config-additional-properties string           virtual-device-vendor-config-additional-properties (JSON)
      --virtual-device-vendor-config-admin-password string                  The administrative password of the device. You can use it to log in to the console. This field is not available for all device types. Should be at least 6 characters long and must include an uppercase letter and a number. This field may be required for some vendors.
      --virtual-device-vendor-config-appliance-tag string                   The appliance tag.
      --virtual-device-vendor-config-connect-to-cloud-vision[=true|false]   Whether you want your Arista device to connect to Cloud Vision. Only relevant for Arista devices.
      --virtual-device-vendor-config-controller-fqdn string                 Controller FQDN
      --virtual-device-vendor-config-controller1 string                     For Fortinet devices, this is the System IP address.
      --virtual-device-vendor-config-controller2 string                     Controller 2 IP address
      --virtual-device-vendor-config-cvaas-port string                      Cloud Vision As-a-Service port.
      --virtual-device-vendor-config-cvp-fqdn string                        Fully qualified domain name for Cloud Vision As-a-Service.
      --virtual-device-vendor-config-cvp-ip-address string                  Cloud Vision IP address.
      --virtual-device-vendor-config-cvp-port string                        Cloud Vision port.
      --virtual-device-vendor-config-cvp-token string                       Cloud Vision token.
      --virtual-device-vendor-config-cvp-type string                        virtual-device-vendor-config-cvp-type
      --virtual-device-vendor-config-hostname string                        The host name.
      --virtual-device-vendor-config-license-id string                      License Id. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-license-key string                     License key
      --virtual-device-vendor-config-license-secret string                  License secret
      --virtual-device-vendor-config-local-id string                        Local ID
      --virtual-device-vendor-config-management-type string                 virtual-device-vendor-config-management-type
      --virtual-device-vendor-config-panorama-auth-key string               Provide this field to have Panorama integration. Relevant for Palo Alto Self-Configured devices with Internet Access
      --virtual-device-vendor-config-panorama-ip-address string             Provide this field to have Panorama integration. Relevant for Palo Alto Self-Configured devices with Internet Access
      --virtual-device-vendor-config-private-address string                 Private address. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-private-cidr-mask string               Private CIDR mask. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-private-gateway string                 Private gateway. Only relevant for BlueCat devices.
      --virtual-device-vendor-config-provisioning-key string                Only relevant for Zscaler devices
      --virtual-device-vendor-config-remote-id string                       Remote ID
      --virtual-device-vendor-config-root-password string                   Root password
      --virtual-device-vendor-config-serial-number string                   Serial number
      --virtual-device-vendor-config-site-id string                         Physical location within the Viptela overlay network, such as a branch office, or a campus (relevant only for Cisco SD-WANs)
      --virtual-device-vendor-config-system-ip-address string               IP assigned to the router and vSmart controller (relevant only for Cisco SD-WANs)
      --virtual-device-vendor-config-user-name string                       This field is rel
      --virtual-device-version string                                       Version.
      --virtual-device-virtual-device-name string                           Virtual device name for identification. This should be minimum 3 and maximum 50 characters long.
```

## delete-virtual-device-by-uuid

Delete Virtual Device By Uuid

Delete a virtual device. For some device types (e.g., Palo Alto devices), you also need to provide a deactivation key as a body parameter. For a device pair, the deleteRedundantDevice field must be marked True so we delete both the devices simultaneously.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device delete-virtual-device-by-uuid [flags]
```

**Options**

```
      --delete-redundant-device[=true|false]                   delete-redundant-device field
      --deletion-info-additional-properties string             deletion-info-additional-properties (JSON)
      --deletion-info-deactivation-key string                  If you do not provide a deactivation key for a Palo Alto BYOL device, you must contact your vendor to release the license.
      --deletion-info-secondary-additional-properties string   deletion-info-secondary-additional-properties (JSON)
      --deletion-info-secondary-deactivation-key string        Object that holds the secondary deactivation key for a redundant device. If you do not provide a deactivation key for a Palo Alto BYOL device, you must contact your vendor to release the license.
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --uuid string                                            Unique Id of a Virtual Device (required)
```

## get-device-reload-by-uuid

List Device Reload History By Uuid

Returns the reload history of a device. Please send the unique Id of the device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-device-reload-by-uuid [flags]
```

**Options**

```
      --limit int                    limit field
      --offset int                   offset field
      --request string               JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string   Unique ID of a virtual device. (required)
```

## get-device-upgrade-by-uuid

Get Device Upgrade History

Returns the upgrade history of a device. Please send the unique Id of the device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-device-upgrade-by-uuid [flags]
```

**Options**

```
      --limit int                    limit field
      --offset int                   offset field
      --request string               JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string   Unique ID of a virtual device. (required)
```

## get-interface-statistics-by-uuid

Get Interface Statistics

Returns the throughput statistics of a device interface. Pass the unique Id of the device and the interface Id as path parameters.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-interface-statistics-by-uuid [flags]
```

**Options**

```
      --interface-id string          Interface Id (required)
      --request string               JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string   Unique Id of a device (required)
```

## get-virtual-device-by-uuid

Get Virtual Device By Uuid

Returns the virtual device details of an existing device on the Network Edge platform. You must provide the unique ID of the existing device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-virtual-device-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      uuid (required)
```

## get-virtual-device-interfaces-by-uuid

Get Device Interfaces

Returns the status of the interfaces of a device. You must pass the unique Id of the device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-virtual-device-interfaces-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      uuid (required)
```

## get-virtual-devices

Get Virtual Devices

Returns all virtual devices available on the Network Edge platform.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-virtual-devices [flags]
```

**Options**

```
      --account-ucm-id string                         account-ucm-id field
      --limit int                                     limit field
      --metro-code string                             metro-code field
      --offset int                                    offset field
      --project-ids string                            project-ids field
      --request string                                JSON payload for additional optional fields not exposed as flags
      --search-text string                            search-text field
      --show-only-sub-customer-devices[=true|false]   show-only-sub-customer-devices field
      --sort string                                   sort field (JSON or string)
      --status string                                 status field
```

## ping-device-by-uuid

Ping Virtual Device

Pings a virtual device to ensure it's reachable. At this point, you can only ping a few SELF-CONFIGURED devices.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device ping-device-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Virtual Device unique Id (required)
```

## update-additional-bandwidth-by-uuid

Update Additional Bandwidth of Virtual Device

You can use this method to change or add additional bandwidth to a virtual device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device update-additional-bandwidth-by-uuid [flags]
```

**Options**

```
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-bandwidth int       Additional bandwidth in Mbps.
      --request-additional-properties string   request-additional-properties (JSON)
      --uuid string                            The unique Id of a virtual device (required)
```

## update-virtual-device-by-uuid

Update Virtual Device By Uuid

Updates certain fields of a virtual device. You can only update the name, term length, status, and notification list of a virtual device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device update-virtual-device-by-uuid [flags]
```

**Options**

```
      --request string                                                                   JSON payload for additional optional fields not exposed as flags
      --uuid string                                                                      Unique Id of a Virtual Device (required)
      --virtual-device-update-request-dto-additional-properties string                   virtual-device-update-request-dto-additional-properties (JSON)
      --virtual-device-update-request-dto-auto-renewal-opt-out[=true|false]              By default, the autoRenewalOptOut field is false. Set it to true if you do not want to automatically renew your terms. Your device will move to a monthly cycle at the expiration of the current terms.
      --virtual-device-update-request-dto-cluster-name string                            Cluster name. This should be a minimum of 3 and a maximum of 50 characters.
      --virtual-device-update-request-dto-core int                                       Use this field to resize your device. When you call this API for device resizing, you cannot change other fields simultaneously.
      --virtual-device-update-request-dto-notifications string                           virtual-device-update-request-dto-notifications (JSON array)
      --virtual-device-update-request-dto-status string                                  virtual-device-update-request-dto-status
      --virtual-device-update-request-dto-term-length string                             Term length in months.
      --virtual-device-update-request-dto-term-length-effective-immediate[=true|false]   By default, this field is true. Set it to false if you want to change the term length at the end of the current term. You cannot downgrade the term length before the end of your current term.
      --virtual-device-update-request-dto-vendor-config-additional-properties string     virtual-device-update-request-dto-vendor-config-additional-properties (JSON)
      --virtual-device-update-request-dto-vendor-config-disable-password[=true|false]    Disable device password.
      --virtual-device-update-request-dto-virtual-device-name string                     Virtual device name. This should be a minimum of 3 and a maximum of 50 characters.
```
