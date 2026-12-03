# Common Functions

## VcenterAuth
Takes in the credential and server information for a vCenter account with the adequate level of permissions to authenticate with vCenter, register new VMs, convert VMs into templates, query for resources such as datacenters, datastores, resource pools, and folders to get the object's ID. The result is a token that will be used to authorize subsequent vSphere API calls.

As part of this process, the provided vCenter server name/IP is checked for a web protocol; if none is present, 'https://' is added (see `AddHttpsProtocol`).

The login is never retried over plain 'http://', because that would send the credentials unencrypted. If vCenter rejects the login (HTTP 401/403), an error asking you to check the user name and password is logged and an empty token is returned. Any other non-success status is logged with its status code and also returns an empty token. Callers should treat an empty token as a failed login.

Certificate verification is on by default. For a vCenter with a self-signed certificate, set `VSPHERE_INSECURE_SKIP_TLS_VERIFY=true` rather than switching to http.

#### Inputs
| Name    | Description                                                                                   | Type    | Required |
|---------|-----------------------------------------------------------------------------------------------|---------|:--------:|
| user    | Username of the vCenter account that will be performing the operations (ex: jdoe@domain.com)  | string  | TRUE     |
| pass    | Password for the provided vCenter account                                                     | string  | TRUE     |
| server  | FQDN or IP address of the target vCenter server                                               | string  | TRUE     |

#### Outputs
| Name   | Description                                                                                               | Type     |
|--------|-----------------------------------------------------------------------------------------------------------|----------|
| token  | Token resulting from a successful vCenter authentication request; used to authorize subsequent API calls  | string   |


## AddHttpsProtocol
Looks at the server address and if it's missing 'http' (accounting for either http or https), the function prefixes the server with 'https://' first and tries the authentication. If the server address already contains the http/https protocol, the existing name is returned. 

This supports the `VcenterAuth` function to ensure the provided server address is formatted for the API call.

#### Inputs
| Name       | Description                                        | Type     | Required |
|------------|----------------------------------------------------|----------|:--------:|
| server     | FQDN or IP address of the target vCenter server    | string   | TRUE     |

#### Outputs
| Name                | Description                        | Type     |
|---------------------|------------------------------------|----------|
| serverUrl / server* | URL of the target vCenter server   | string   |
* If server address already contains http/https protocol


## AddHttpProtocol
Looks for 'https://' in the server address and replaces it with 'http://'. If the address already contains 'http', it is returned as-is; otherwise 'http://' is added.

**Not used by `VcenterAuth`.** Earlier versions retried a rejected login over 'http://' using this function, which sent the credentials unencrypted; that retry has been removed. The function is kept for compatibility only.

#### Inputs
| Name       | Description                                        | Type     | Required |
|------------|----------------------------------------------------|----------|:--------:|
| server     | FQDN or IP address of the target vCenter server    | string   | TRUE     |

#### Outputs
| Name                | Description                        | Type     |
|---------------------|------------------------------------|----------|
| serverUrl / server* | URL of the target vCenter server   | string   |
* If server address already contains http/https protocol


## TrimUrlProtocol
Checks for and if exists, trims off 'http://' or 'https://' from the URL to get the server address. This is primarily used to support the Govmomi package functions that require the username and password of the vCenter account passed in as part of the server URL to authenticate.

#### Inputs
| Name       | Description                       | Type    | Required |
|------------|-----------------------------------|---------|:--------:|
| serverUrl  | URL of the target vCenter server  | string  | TRUE     |

#### Outputs
| Name                | Description                                      | Type     |
|---------------------|--------------------------------------------------|----------|
| server / serverUrl* | FQDN or IP address of the target vCenter server  | string   |
* If the http/https protocol isn't found in the server address, the server address is left as-is and returned


## TrimQuotes
This function removes the inherent quotes from the string and returns the result. This is required when passing the vCenter `vmware-api-session-id` token in subsequent vSphere API calls otherwise the call will fail.

#### Inputs
| Name | Description                                 | Type    | Required |
|------|---------------------------------------------|---------|:--------:|
| s    | String that should have its quotes removed  | string  | TRUE     |

#### Outputs
| Name | Description                           | Type    |
|------|---------------------------------------|---------|
| s    | Resulting string with quotes removed  | string  |


## RenameFile
Takes in the full path to the file and renames it to the new file path. This function supports renaming a VMTX file (VM Template) to VMX file (virtual machine) so that it can be imported into vCenter before we convert it back to a template. (We can only import VMX files.)

#### Inputs
| Name         | Description                                   | Type     | Required |
|--------------|-----------------------------------------------|----------|:--------:|
| oldFilePath  | Full path to the file that will be renamed    | string   | TRUE     |
| newFilePath  | Full path to the resulting file after rename  | string   | TRUE     |

#### Outputs
| Name     | Description                          | Type    |
|----------|--------------------------------------|---------|
| (result) | Returns either "Failed" or "Success" | string  |


## CheckDirAndCreate
Takes in the full path to the desired directory structure and sees if it exists. If the directory doesn't exist, it will create it. It will then check to see if the directory was successfully created and log either success or failure of the creation.

#### Inputs
| Name     | Description                                       | Type     | Required |
|----------|---------------------------------------------------|----------|:--------:|
| dirPath  | Directory path to check and create, if necessary  | string   | TRUE     |

#### Outputs
| Name     | Description                         | Type    |
|----------|-------------------------------------|---------|
| (result) | Returns "Completed directory check" | string  |


## MoveFiles
Takes in source and destination directories as well as a list of files to move. It will first call `CheckDirAndCreate` to ensure the destination directory actually exists, and create it if necessary. Next, for each file in the list, it will form the source and destation file paths with file name (ex: souce: E:\\Lab\\myfile.txt, dest: E:\\Lab\\folder\\myfile.txt), and then it will move the file to the destination.

#### Inputs
| Name      | Description                                          | Type     | Required |
|-----------|------------------------------------------------------|----------|:--------:|
| fileList  | List of files to be moved                            | []string | TRUE     |
| sourceDir | Directory path where the files will be sourced from  | string   | TRUE     |
| destDir   | Directory path where the files will be moved to      | string   | TRUE     |

#### Outputs

No outputs.


## GetFileType
Takes in the path to a file and extracts the file extension. The file extension (without leading ".") is then returned. 

This supports the `CheckFileConvert` function which uses an image's primary Artifactory download URI to determine the image type and then converts it to a VMX as appropriate in prep to import it into vCenter. The download URI used should end with OVA, OVF, or VMTX.

#### Inputs
| Name      | Description                                                                          | Type    | Required |
|-----------|--------------------------------------------------------------------------------------|---------|:--------:|
| filePath  | Path to the image file (extracted from the image's primary Artifactory download URI) | string  | TRUE     |

#### Outputs
| Name | Description                | Type     |
|------|----------------------------|----------|
| ext  | Extracted file extension   | string   |


## ParseUriForFilename
Takes in either the image's Artifactory artifact URI or download URI address for the primary image file (OVA, OVF, or VMTX) and parses it for the file name. If the URI doesn't contain a file extension, it will log an error that the URI doesn't contain a complete filename, but it will still return the last segment in the URI provided.

#### Inputs
| Name         | Description                                                 | Type     | Required |
|--------------|-------------------------------------------------------------|----------|:--------:|
| artifactUri  | An image's Artifactory artifact or download URI address     | string   | TRUE     |

#### Outputs
| Name        | Description                                                 | Type    |
|-------------|-------------------------------------------------------------|---------|
| fileName    | Resulting file name parsed from the artifact's URI address  | string  |


## ParseFilenameForImageName
Takes in the image's primary filename (OVA, OVF, or VMTX file) and strips off the extension to get the resulting image name.

#### Inputs
| Name       | Description                                                | Type     | Required |
|------------|------------------------------------------------------------|----------|:--------:|
| fileName   | Primary filename of a given image (OVA, OVF, or VMTX file) | string   | TRUE     |

#### Outputs
| Name        | Description                                     | Type     |
|-------------|-------------------------------------------------|----------|
| imageName   | Name of the image extracted from the file name  | string   |


## CheckPathType
Checks the provided path to see if it's Unix-based (has '/') or Windows-based (has '\'). This is often used in combination with `CheckAddSlashToPath` to add the appropriate ending slash type to given path if needed.

#### Inputs
| Name  | Description                                          | Type   | Required |
|-------|------------------------------------------------------|--------|:--------:|
| path  | Path to provided directory; such as Output Directory | string | TRUE     |

#### Outputs
| Name       | Description                                        | Type |
|------------|----------------------------------------------------|------|
| isWinPath  | Returns true of the provided path is Windows-based | bool |


## FileNamePathFromWin
Takes in the full Windows-based file path and returns the separated filename and filepath.

#### Inputs
| Name  | Description                                          | Type   | Required |
|-------|------------------------------------------------------|--------|:--------:|
| path  | Path to provided directory; such as Output Directory | string | TRUE     |

#### Outputs
| Name     | Description                                        | Type   |
|----------|----------------------------------------------------|--------|
| fileName | filename with extension                            | string |
| filePath | Windows-based directory path, without the filename | string |


## FileNamePathFromLnx
Takes in the full Linux-based file path and returns the separated filename and filepath.

#### Inputs
| Name  | Description                                          | Type   | Required |
|-------|------------------------------------------------------|--------|:--------:|
| path  | Path to provided directory; such as Output Directory | string | TRUE     |

#### Outputs
| Name     | Description                                      | Type   |
|----------|--------------------------------------------------|--------|
| fileName | filename with extension                          | string |
| filePath | Linux-based directory path, without the filename | string |


## GetBaseImagePathWin
Used with `SetPathNoDownload` to establish the target paths for the conversion process when the download step is skipped and for some reason the image path is not in the format of 'image_name\image_name.ext'. Based on the Windows path type, it gets the filename supplied in the source path and it's parent directory (without leading or ending slashes). `SetPathNoDownload` then uses this information to set the target directory based on the image type; and making the assumption that the converted image files will be placed in the same directory as the source image files for neatness.

#### Inputs
| Name       | Description                              | Type   | Required |
|------------|------------------------------------------|--------|:--------:|
| sourcePath | Full file path to the source image files | string | TRUE     |

#### Outputs
| Name      | Description                                                        | Type   |
|-----------|--------------------------------------------------------------------|--------|
| fileName  | Name and extension of the source image file (ex: win22.ova)        | string |
| parentDir | The parent directory in the source path that houses the image file | string |


## GetBaseImagePathLnx
Used with `SetPathNoDownload` to establish the target paths for the conversion process when the download step is skipped and for some reason the image path is not in the format of 'image_name\image_name.ext'. Based on the Linux path type, it gets the filename supplied in the source path and it's parent directory (without leading or ending slashes). `SetPathNoDownload` then uses this information to set the target directory based on the image type; and making the assumption that the converted image files will be placed in the same directory as the source image files for neatness.

#### Inputs
| Name       | Description                              | Type   | Required |
|------------|------------------------------------------|--------|:--------:|
| sourcePath | Full file path to the source image files | string | TRUE     |

#### Outputs
| Name      | Description                                                        | Type   |
|-----------|--------------------------------------------------------------------|--------|
| fileName  | Name and extension of the source image file (ex: rhel9.ova)        | string |
| parentDir | The parent directory in the source path that houses the image file | string |


## CheckAddSlashToPath
Used with `CheckPathType`; based on path type (Windows vs. Unix), checks the provided path to see if it ends with the appropriate back or forward slashes. If not present, the function will add a slash as appropriate to the platform type. This ensures the output directory path provided is formatted as required.

#### Inputs
| Name       | Description                                              | Type   | Required |
|------------|----------------------------------------------------------|--------|:--------:|
| inputStr   | String that was provided through some kind of user input | string | TRUE     |
| actualStr  | String pulled from actual object name                    | string | TRUE     |

#### Outputs
| Name       | Description                                               | Type |
|------------|-----------------------------------------------------------|------|
| true/false | Returns true if compared string match, regardless of case | bool |


## TrimDriveLetter
For a Windows-based path, if path contains ":", it trims off `[letter]:\`. For example:  'c:\\lab\\rat.txt' becomes 'lab\\rat.txt'. If the path doesn't contain ":", then the original path is returned

This is used as the first step in forming the vmPathName in prep for the `RegisterVm` function.

#### Inputs
| Name | Description             | Type   | Required |
|------|-------------------------|--------|:--------:|
| path | Windows-based file path | string | TRUE     |

#### Outputs
| Name                | Description                                           | Type   |
|---------------------|-------------------------------------------------------|--------|
| remainingPath / path| File path without the leading drive letter (ex: c:\\) | string |


## SwapSlashes
Looks for Windows-based, backslash style pathing and changes to Unix-based, forward-slash style path. If no backlashes are found, then the original path is returned.

This is used as the next step in forming the vmPathName in prep for the `RegisterVm` function.

#### Inputs
| Name   | Description                          | Type   | Required |
|--------|--------------------------------------|--------|:--------:|
| path   | File path to be checked and modified | string | TRUE     |

#### Outputs
| Name           | Description                                  | Type |
|----------------|----------------------------------------------|------|
| newPath / path | File path in Unix-style forward-slash format | bool |


## SetLoggingLevel
Sets the desired logging level and returns the slog.Level equivalent value to be used by the logging handlers (LogTxtHandler or LogJsonHandler). The level comes from the global variable `util.Logging` when a caller sets it; otherwise it is read from the `LOGGING` environment variable (case-insensitive). This lets the level be set for Packer plugin runs, where nothing sets `util.Logging`. If neither is set, the level defaults to INFO.

#### Inputs
Takes no inputs

#### Outputs
| Name      | Description                                                                                | Type       |
|-----------|--------------------------------------------------------------------------------------------|------------|
| logLevel  | Will be slog.LevelInfo, slog.LevelWarn, slog.LevelError, or slog.LevelDebug based on input | slog.Level |


## LogTxtHandler
Takes in the appropriate logging level type from `SetLoggingLevel()` and sets the level in the handler options. Then a new Text handler interface is created with the specified logging format and defines where they are written to, in this case, **Stderr**. (Stderr is used because a Packer plugin's stdout is reserved for the plugin protocol and is not captured; stderr is copied into Packer's log, e.g. with `PACKER_LOG=1`.)

Output example:  `time=2024-12-02T10:35:41.267-07:00 level=INFO msg="This is your info message."`

#### Inputs
| Name        | Description                                             | Type     | Required |
|-------------|---------------------------------------------------------|----------|:--------:|
| LOGGING     | Desired log level; Accepts: INFO, WARN, ERROR, DEBUG    | string   | FALSE    |

#### Outputs
| Name      | Description                                                                                | Type       |
|-----------|--------------------------------------------------------------------------------------------|------------|
| logLevel  | Will be slog.LevelInfo, slog.LevelWarn, slog.LevelError, or slog.LevelDebug based on input | slog.Level |

#### Usage
Example: `someLogLevel := common.SetLoggingLevel()`
         `common.LogTxtHandler(someLogLevel).Info("Info stuff. All is well!")`
         `common.LogTxthandler(someLogLevel).Debug("Found object: test-artifact.txt")`

If 'INFO' is set (via `LOGGING` or `util.Logging`), then only the .Info, .Warn, and .Error logs will be output.
If 'WARN' is set, then only .Warn, and .Error logs will be output.
If 'ERROR' is set, then only .Error logs will be output.
If 'DEBUG' is set, then all logs - .Info, .Warn, .Error, and .Debug - will be output.


## LogJsonHandler
Takes in the appropriate logging level type from `SetLoggingLevel()` and sets the level in the handler options. Then a new JSON handler interface is created with the specified logging format and defines where they are written to, in this case, **Stderr** (see LogTxtHandler). The JSON handler is useful for parsing and performing other actions based on the output, or writing to an external logging system.

Output example:  `{"time":"2024-12-02T10:13:31.252815-07:00","level":"INFO","msg":"Some JSON Info message."}`

#### Inputs
| Name        | Description                                             | Type     | Required |
|-------------|---------------------------------------------------------|----------|:--------:|
| LOGGING     | Desired log level; Accepts: INFO, WARN, ERROR, DEBUG    | string   | FALSE    |

#### Outputs
| Name      | Description                                                                                | Type       |
|-----------|--------------------------------------------------------------------------------------------|------------|
| logLevel  | Will be slog.LevelInfo, slog.LevelWarn, slog.LevelError, or slog.LevelDebug based on input | slog.Level |

#### Usage
Example: `someLogLevel := common.SetLoggingLevel()`
         `common.LogJsonHandler(someLogLevel).Info("Info stuff. All is well!")`
         `common.LogJsonhandler(someLogLevel).Debug("Found object: test-artifact.txt")`

If 'INFO' is set (via `LOGGING` or `util.Logging`), then only the .Info, .Warn, and .Error logs will be output.
If 'WARN' is set, then only .Warn, and .Error logs will be output.
If 'ERROR' is set, then only .Error logs will be output.
If 'DEBUG' is set, then all logs - .Info, .Warn, .Error, and .Debug - will be output.