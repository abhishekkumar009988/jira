# MCP Server Tool Contracts (Planned — Phase 8)

Default pilot mode: **read-only**, tenant-validated, zero unrestricted DB or filesystem access, zero secret exposure.

## Planned Read Tools
- `list_projects`, `get_my_tasks`, `get_task`, `search_tasks`
- `get_project_progress`, `get_project_risks`, `get_bug_details`
- `get_failed_tests`, `get_related_commits`, `get_pull_requests`
- `get_release_status`, `find_similar_bugs`, `get_documentation`
- `get_subscription_usage`, `get_team_capacity`

## Planned Controlled Write Tools (require explicit confirmation + audit log)
- `create_task`, `create_bug`, `add_comment`, `update_task_status`, `request_review`, `generate_daily_report`

Not started as a live MCP server in Phase 2.
