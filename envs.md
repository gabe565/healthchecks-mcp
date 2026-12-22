# Environment Variables

## Config

 - `HEALTHCHECKS_URL` (default: `https://healthchecks.io`) - Healthchecks URL. Change this for self-hosted instances.
 - `HEALTHCHECKS_API_KEY` - Healthchecks project API key. Required unless HEALTHCHECKS_API_KEY_FILE is set.
 - `HEALTHCHECKS_API_KEY_FILE` (from-file) - Path to a file containing the API key. Used when HEALTHCHECKS_API_KEY is unset.
 - `ALLOW_WRITES` (default: `false`) - Expose tools that create, change or delete checks. Needs a read-write API key.
 - `DENY_TOOLS` (comma-separated) - Tools to hide, e.g. healthchecks_delete_check. The server won't start if a name is unknown.
 - `TRANSPORT` (default: `stdio`) - MCP transport (one of stdio, http).
 - `LISTEN_ADDRESS` (default: `:8080`) - HTTP transport bind address.
 - `HTTP_TOKEN` - Bearer token that clients must send to the HTTP transport. Required when TRANSPORT=http.
 - `HTTP_TOKEN_FILE` (from-file) - Path to a file containing the HTTP bearer token. Used when HTTP_TOKEN is unset.
 - `LOG_LEVEL` (default: `info`) - Log level (one of debug, info, warn, error).

