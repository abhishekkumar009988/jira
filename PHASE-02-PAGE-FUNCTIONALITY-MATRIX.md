# ProjectOS — Phase 2 Page Functionality Matrix

Audited directly from `apps/web/src/app/router.tsx` (total explicit routes: **53**, plus wildcard `*` fallback = 54 entries).

## Live Database-Backed Functional Routes (18)
| # | Route | Component | Category | DB / API Persistence |
|---|---|---|---|---|
| 1 | `/` | `OwnerDashboardPage` | Fully Functional | Live PG17 summary, 10 KPIs, 2 modular ECharts, Project Health Matrix, activity; Financials & AI Briefing labeled Preview |
| 2 | `/dashboards/developer` | `DeveloperDashboardPage` | Fully Functional | Live queue, bugs, blockers; Git/VS Code/AI actions explicitly disabled |
| 3 | `/dashboards/pm` | `ProjectManagerDashboardPage` | Fully Functional | Live planned-vs-actual gap & open workload |
| 4 | `/client-portal` | `ClientPortalPage` | Development Preview (Live filter) | Strict `client_visible` projection only; demos/invoices labeled Phase 6/10 |
| 5 | `/my-work` | `WorkItemsPage` | Fully Functional | Live filter/search/sort + Task Detail Drawer |
| 6 | `/inbox` | `NotificationsPage` | Fully Functional | Live DB notifications + mark-read |
| 7 | `/notifications` | `NotificationsPage` | Fully Functional | Live DB notifications + mark-read |
| 8 | `/activity` | `ActivityPage` | Fully Functional | Live chronological `activity_logs` |
| 9 | `/favorites` | `ProjectsPage` | Fully Functional | Live projects list/grid |
| 10 | `/projects` | `ProjectsPage` | Fully Functional | Create, search, filter, sort, list/grid, archive, restore |
| 11 | `/projects/:id` | `ProjectDetailPage` | Fully Functional | Edit with optimistic lock v-check, health snapshot, project tasks |
| 12 | `/work-items` | `WorkItemsPage` | Fully Functional | Search (FTS), filters, `?item=` deep link, Task Detail Drawer (comments, history, validated transitions, 409 comparison & reapply) |
| 13 | `/bugs` | `WorkItemsPage (bugsOnly)` | Fully Functional | Live bug filter + Task Detail Drawer |
| 14 | `/boards` | `KanbanBoardPage` | Fully Functional | 8 columns, `dnd-kit`, WIP limits, Prev/Next keyboard controls, rollback on API failure |
| 15 | `/employees` | `EmployeesPage` | Fully Functional | Live org members & role badges |
| 16 | `/admin/diagnostics` | `DiagnosticsPage` | Fully Functional | Live API, PG17 latency, Redis status, WS status, Outbox/Worker metrics, AI safety policy |
| 17 | `/settings/profile` | `PersonalSettingsPage` | Fully Functional | Theme (light/dark/system), reduced motion, density saved to PG17 + EN/HI/PA font check |
| 18 | `/showcase` | `ShowcasePage` | Fully Functional (Dev) | Reusable UI states, contrast, typography & Indic script checks |

## Honest Future-Phase Preview / Planned Routes (35 + Fallback)
Every route below renders a dedicated `PlannedFeaturePage` (or `LandingPreviewPage`) explaining its target phase, required dependency, planned capabilities, and **disabled** future buttons — zero fake actions, zero blank screens, zero broken routes.

| Route | Target Phase | Status |
|---|---|---|
| `/landing` | Showcase | Development Preview |
| `/login` | Phase 3 | Preview (OIDC/MFA/Passkeys) |
| `/settings/organization`, `/settings/security`, `/admin/audit-logs` | Phase 3 | Preview |
| `/backlog`, `/sprints`, `/milestones`, `/documents`, `/admin/recycle-bin` | Phase 4 | Preview / Planned |
| `/engineering/repositories`, `/branches`, `/commits`, `/pull-requests`, `/builds`, `/deployments`, `/releases` | Phase 5 | Planned |
| `/testing/cases`, `/testing/runs`, `/integrations/webhooks` | Phase 5 | Planned |
| `/support`, `/support/feedback` | Phase 6 | Preview / Planned |
| `/calendar`, `/roadmap`, `/timeline`, `/dependencies`, `/capacity`, `/resources`, `/risks`, `/leave-calendar`, `/reports` | Phase 7 | Preview / Planned |
| `/integrations/mcp` | Phase 8 | Planned |
| `/monitoring/errors`, `/ai/assistant`, `/ai/suggestions`, `/automation` | Phase 9 | Preview / Planned |
| `/clients`, `/finance`, `/finance/invoices`, `/subscriptions` | Phase 10 | Preview / Planned |
| `/import-export`, `/integrations` | Phase 5–11 | Preview / Planned |
| `/admin/backup` | Phase 12 | Planned |
| `/help` | Phase 2 | Reference (Keyboard Shortcuts) |
| `*` | Fallback | Friendly Not Found |

**Broken Routes:** `0`  
**Blank / Uncaught Error Routes:** `0`
