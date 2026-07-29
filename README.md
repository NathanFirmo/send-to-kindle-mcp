# send-to-kindle-mcp

Small Go MCP server for sending AI-generated reading material to Kindle.

It exposes MCP tools that let an AI assistant:

- convert Markdown or plain text into an EPUB and email it to Kindle
- email an existing Kindle-compatible file, such as EPUB, PDF, TXT, HTML, DOC, or DOCX

The server runs over stdio and sends files through SMTP.

## Requirements

- Go 1.22.5 or newer
- Task, optional, for the provided `Taskfile.yaml`
- An SMTP account that can send mail, such as Gmail with an app password
- Your Kindle email address, usually visible in Amazon Kindle settings
- The sender address added to Amazon's approved personal document email list

## Build

With Task:

```bash
task build
```

Or directly with Go:

```bash
go build -o bin/send-to-kindle-mcp ./cmd/send-to-kindle-mcp
```

Use an absolute path to the built binary in MCP client configuration:

```bash
realpath bin/send-to-kindle-mcp
```

## Configuration

Set SMTP and Kindle delivery settings in the MCP server environment.

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `SEND_TO_KINDLE_SMTP_HOST` | No | `smtp.gmail.com` | SMTP host. |
| `SEND_TO_KINDLE_SMTP_PORT` | No | `587` | SMTP port. Use `465` for implicit TLS. |
| `SEND_TO_KINDLE_SMTP_USERNAME` | Yes | local development default | SMTP username. |
| `SEND_TO_KINDLE_SMTP_PASSWORD` | Yes | none | SMTP password or Gmail app password. |
| `SEND_TO_KINDLE_FROM` | Yes | local development default | Sender email address. |
| `SEND_TO_KINDLE_TO` | Yes | local development default | Kindle delivery email address. |
| `GOOGLE_SMTP_USERNAME` | No | none | Fallback for `SEND_TO_KINDLE_SMTP_USERNAME`. |
| `GOOGLE_SMTP_PASS` | No | none | Fallback for `SEND_TO_KINDLE_SMTP_PASSWORD`. |

Recommended Gmail settings:

```bash
export SEND_TO_KINDLE_SMTP_HOST=smtp.gmail.com
export SEND_TO_KINDLE_SMTP_PORT=587
export SEND_TO_KINDLE_SMTP_USERNAME=you@example.com
export SEND_TO_KINDLE_SMTP_PASSWORD="your-app-password"
export SEND_TO_KINDLE_FROM=you@example.com
export SEND_TO_KINDLE_TO=your-kindle-address@kindle.com
```

Run the doctor command before wiring the server into an MCP client:

```bash
bin/send-to-kindle-mcp doctor
```

## Codex Setup

Codex reads MCP servers from `~/.codex/config.toml`. Add this block and replace the placeholders with your absolute binary path and email settings:

```toml
[mcp_servers.send-to-kindle]
command = "/absolute/path/to/send-to-kindle-mcp/bin/send-to-kindle-mcp"
args = ["mcp"]
enabled = true
startup_timeout_ms = 20000

[mcp_servers.send-to-kindle.env]
SEND_TO_KINDLE_SMTP_HOST = "smtp.gmail.com"
SEND_TO_KINDLE_SMTP_PORT = "587"
SEND_TO_KINDLE_SMTP_USERNAME = "you@example.com"
SEND_TO_KINDLE_SMTP_PASSWORD = "your-app-password"
SEND_TO_KINDLE_FROM = "you@example.com"
SEND_TO_KINDLE_TO = "your-kindle-address@kindle.com"
```

Then verify the server is registered:

```bash
codex mcp list
codex mcp get send-to-kindle
```

Restart Codex after editing `~/.codex/config.toml`. In an interactive Codex session, use `/mcp` to inspect connected MCP servers and tools.

## Claude Setup

### Claude Code

Add the server to Claude Code with the CLI:

```bash
claude mcp add send-to-kindle --scope user \
  --env SEND_TO_KINDLE_SMTP_HOST=smtp.gmail.com \
  --env SEND_TO_KINDLE_SMTP_PORT=587 \
  --env SEND_TO_KINDLE_SMTP_USERNAME=you@example.com \
  --env SEND_TO_KINDLE_SMTP_PASSWORD=your-app-password \
  --env SEND_TO_KINDLE_FROM=you@example.com \
  --env SEND_TO_KINDLE_TO=your-kindle-address@kindle.com \
  -- /absolute/path/to/send-to-kindle-mcp/bin/send-to-kindle-mcp mcp
```

Verify the server:

```bash
claude mcp list
claude mcp get send-to-kindle
```

For project-local configuration, use `--scope project`. Claude Code will create or update `.mcp.json` in the project.

### Claude Desktop

Claude Desktop can also load local MCP servers from its desktop configuration file. Add the server under `mcpServers`:

```json
{
  "mcpServers": {
    "send-to-kindle": {
      "command": "/absolute/path/to/send-to-kindle-mcp/bin/send-to-kindle-mcp",
      "args": ["mcp"],
      "env": {
        "SEND_TO_KINDLE_SMTP_HOST": "smtp.gmail.com",
        "SEND_TO_KINDLE_SMTP_PORT": "587",
        "SEND_TO_KINDLE_SMTP_USERNAME": "you@example.com",
        "SEND_TO_KINDLE_SMTP_PASSWORD": "your-app-password",
        "SEND_TO_KINDLE_FROM": "you@example.com",
        "SEND_TO_KINDLE_TO": "your-kindle-address@kindle.com"
      }
    }
  }
}
```

Restart Claude Desktop after changing the configuration.

## CLI Usage

Build an EPUB from Markdown and send it:

```bash
send-to-kindle-mcp send-md research.md -title "Research Notes"
```

Build an EPUB without sending it:

```bash
send-to-kindle-mcp send-md research.md -title "Research Notes" -no-send -out dist/research.epub
```

Send an existing file:

```bash
send-to-kindle-mcp send-file book.epub -subject "Read later"
```

Run the MCP server over stdio:

```bash
send-to-kindle-mcp mcp
```

## MCP Tools

### `send_to_kindle_markdown`

Builds an EPUB from generated Markdown or plain text and sends it.

Arguments:

- `title`: document title
- `markdown`: Markdown content
- `content`: alias for `markdown`
- `format`: `markdown` or `text`
- `subject`: optional email subject
- `filename`: optional EPUB attachment filename
- `keep_file`: keep the temporary EPUB on disk

### `send_to_kindle_file`

Sends an existing local file.

Arguments:

- `path`: local file path
- `subject`: optional email subject
- `filename`: optional attachment filename

## Troubleshooting

- Run `send-to-kindle-mcp doctor` to verify resolved configuration.
- Use a Gmail app password instead of your normal Gmail password.
- Confirm that `SEND_TO_KINDLE_FROM` is approved in your Amazon Kindle personal document settings.
- Use an absolute binary path in MCP client configuration.
- Rebuild the binary after changing Go source files.
