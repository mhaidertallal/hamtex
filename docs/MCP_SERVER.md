# HAMTEX MCP Stdio Server (`hamtex-mcp-server`)

`cmd/hamtex-mcp-server` exposes a running HAMTEX instance over the Model Context Protocol (MCP) JSON-RPC 2.0 stdio transport so external MCP clients and IDEs can inspect companies, tasks, coverage, findings, egress posture, and reports, or start tasks and finding retests via HAMTEX's authenticated HTTP API.

## Build

```bash
go build -trimpath -o hamtex-mcp-server ./cmd/hamtex-mcp-server
```

## Configuration

| Environment variable | Required | Description |
| --- | --- | --- |
| `HAMTEX_URL` | Yes | Base `http://` or `https://` URL of the HAMTEX server (for example `http://127.0.0.1:8787`). Credentials embedded in the URL are rejected. |
| `HAMTEX_TOKEN` | Recommended | Operator Bearer JWT sent in `Authorization: Bearer <token>`. Never logged or echoed in errors. |

## Security Boundaries

- **No approval-decision tools and Turbo off by default**: `hamtex-mcp-server` does not expose target-gate or command-intercept decision endpoints. `hamtex_create_task` explicitly sends `"turbo": false` unless the caller passes `turbo: true`, so target-gate prompts, command intercepts, and agent-discovered scope additions stay pending for an operator in the Web UI by default. Linking `company_ids` through the operator-authenticated `POST /api/tasks` API enables `target_gate` and records the operator-linked company scope; passing `turbo: true` opts in to Turbo auto-acceptance for non-`HumanOnly` approval requests and auto-promotion of in-scope agent-discovered scope additions.
- **No redirect following**: HTTP redirects are refused so Bearer tokens cannot leak to another origin.
- **Strict argument validation**: `task_id`, `finding_id`, `company_id`, and each entry in `company_ids` (at most 32 unique IDs) must be positive integers before constructing API requests; `hamtex_list_companies`, `hamtex_list_tasks`, `hamtex_create_task`, `hamtex_list_finding_retests`, `hamtex_list_active_retests`, and `hamtex_set_finding_status` require a JSON object, enforce exact case-sensitive field names without duplicates, and reject unknown arguments and trailing JSON before sending a request (`hamtex_set_finding_status` also validates `status` against the exact server triage enum).
- **Bounded payloads**: JSON-RPC input lines are capped at 1 MiB and HTTP responses at 512 KiB (`hamtex_list_companies`, `hamtex_list_finding_retests`, and `hamtex_list_active_retests` return `isError: true` if a response exceeds 512 KiB rather than returning truncated JSON).

## Available Tools

- Read-only: `hamtex_health`, `hamtex_list_companies`, `hamtex_list_tasks` (optional `company_id` filter), `hamtex_get_task`, `hamtex_list_findings`, `hamtex_get_task_coverage`, `hamtex_get_task_frontier`, `hamtex_get_task_egress`, `hamtex_get_task_report`, `hamtex_list_finding_retests`, `hamtex_list_active_retests`
- Operator actions: `hamtex_create_task` (supports optional `company_ids` and `turbo`, defaulting to `turbo: false`), `hamtex_start_finding_retest`, `hamtex_set_finding_status`

### Finding Retests (`hamtex_list_finding_retests`, `hamtex_list_active_retests`)

- `hamtex_list_finding_retests` calls `GET /api/exploration/findings/{id}/retests` and returns `{"retests": [...]}` ordered newest first (`id DESC`), including `id`, `finding_id` (JSON integer), `conversation_id`, `status`, `verdict`, `notes`, `summary`, `evidence`, `error`, `created_at`, `started_at`, and `finished_at`. Internal agent `snapshot` payloads are omitted by the server, an unknown `finding_id` returns `HTTP 404`, and a response exceeding the 512 KiB cap returns `isError: true`.
- `hamtex_list_active_retests` calls `GET /api/exploration/findings/retests/active` and returns `{"retests": [...]}` for all `pending` or `running` finding retests with an associated `conversation_id` across all findings (all tasks as well as standalone/detached findings), ordered ascending by retest ID, with compact status fields (`id`, `finding_id` as a JSON string matching `/api/exploration/findings`, `conversation_id`, `status`). It takes no arguments (omitted `arguments` are normalized to `{}`); explicit non-object values (including `null`) and unexpected fields (such as `task_id` or `finding_id`) are rejected client-side instead of being silently ignored, and a response exceeding the 512 KiB cap returns `isError: true`.

### Finding Triage (`hamtex_set_finding_status`)

`hamtex_set_finding_status` calls `PATCH /api/exploration/findings/{id}` with `{"status": "<value>"}` using the operator Bearer token. Accepted values match HAMTEX's triage states (`pending`, `in_progress`, `confirmed`, `resolved`, `fixed`, `false_positive`, `ignored`, `duplicate`, `risk_accepted`).

The server updates the standalone finding row and mirrors the status onto the originating exploration node (when present) in one transaction; an unknown `finding_id` returns `HTTP 404`. It also attempts to register a status-change notification in that transaction on a best-effort basis; if notification registration fails, the status update still commits and resubmitting the same status does not register the event again. Triage states `false_positive`, `duplicate`, and `ignored` exclude the finding from generated task reports (`hamtex_get_task_report`) and reopen any task goal proved solely by that finding; `fixed` and `risk_accepted` keep the finding counted as a valid finding in task reports and goal proof. Explicit non-object values (including `null`), duplicate or case-variant field names, trailing JSON, and unknown fields (for example `note`) are rejected client-side instead of being silently ignored.
