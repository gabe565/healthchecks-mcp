# Healthchecks MCP

[![Build](https://github.com/gabe565/healthchecks-mcp/actions/workflows/build.yml/badge.svg)](https://github.com/gabe565/healthchecks-mcp/actions/workflows/build.yml)

An [MCP](https://modelcontextprotocol.io) server for [Healthchecks](https://healthchecks.io). Works with healthchecks.io and self-hosted instances that support the [Management API v3](https://healthchecks.io/docs/api/).

## Usage

Create an API key in your project's settings. API keys only have access to one project, so run one server per project.

### Claude Code (stdio)

```shell
go install gabe565.com/healthchecks-mcp@latest
claude mcp add healthchecks -e HEALTHCHECKS_API_KEY=your-api-key -- healthchecks-mcp
```

### Docker (stdio)

```shell
claude mcp add healthchecks -e HEALTHCHECKS_API_KEY=your-api-key -- \
  docker run --rm -i -e HEALTHCHECKS_API_KEY ghcr.io/gabe565/healthchecks-mcp
```

### Docker Compose (streamable HTTP)

This repo includes a [`compose.yaml`](compose.yaml) that reads the API key from `healthchecks_api_key.txt` and the HTTP bearer token from `http_token.txt`. Both files must be readable by the container's user (UID 65532).

```shell
curl -O https://raw.githubusercontent.com/gabe565/healthchecks-mcp/main/compose.yaml
docker compose up -d

claude mcp add --transport http healthchecks http://localhost:8080/mcp \
  --header "Authorization: Bearer your-http-token"
```

`GET /healthz` is a liveness check that doesn't need a token.

### Binary

Download a prebuilt binary from [GitHub Releases](https://github.com/gabe565/healthchecks-mcp/releases), or build from source:

```shell
git clone https://github.com/gabe565/healthchecks-mcp.git
cd healthchecks-mcp
go build
```

## Configuration

The server is configured with environment variables. See [envs.md](envs.md) for the full list.

- For a self-hosted instance, set `HEALTHCHECKS_URL`.
- Tools that change data are hidden unless `ALLOW_WRITES=true`.
- To hide specific tools, set `DENY_TOOLS` to a comma-separated list, e.g. `DENY_TOOLS=healthchecks_delete_check`.
- Claude Code always asks before deleting a check, even if you allowed the tool. Other clients may not.

## Tools

| Tool                             | Description                                     | Read-only API key |
|----------------------------------|-------------------------------------------------|-------------------|
| `healthchecks_list_checks`       | List checks, filtered by tag, slug or status.   | Yes               |
| `healthchecks_get_check`         | Get all settings for a check.                   | Yes               |
| `healthchecks_list_pings`        | List a check's pings.                           | No                |
| `healthchecks_get_ping_body`     | Get the body logged with a ping.                | No                |
| `healthchecks_list_flips`        | List a check's status changes.                  | Yes               |
| `healthchecks_list_integrations` | List notification integrations.                 | No                |
| `healthchecks_list_badges`       | List badge URLs.                                | Yes               |
| `healthchecks_get_status`        | Check that the Healthchecks instance is up.     | Yes               |
| `healthchecks_get_key_info`      | Show the instance, key and its access.          | Yes               |

With `ALLOW_WRITES=true` and a read-write API key:

| Tool                        | Description                                   |
|-----------------------------|-----------------------------------------------|
| `healthchecks_create_check` | Create a check, or update one that matches.   |
| `healthchecks_update_check` | Update a check's settings.                    |
| `healthchecks_pause_check`  | Pause a check.                                |
| `healthchecks_resume_check` | Resume a paused check.                        |
| `healthchecks_delete_check` | Permanently delete a check.                   |

Unlike the API, `healthchecks_create_check` assigns every integration to new checks by default, so they send alerts on failure. When `unique` is set, integrations are left alone unless `channels` is given.
