# GitHub Integration Contracts (Planned — Phase 5)

This directory reserves the contract space for the ProjectOS GitHub App integration.
No live GitHub App credentials or webhooks are connected during Phase 2.

Planned lifecycle:
1. GitHub App installation & org mapping
2. Explicit repository selection & permission consent
3. Webhook ingestion with HMAC-SHA256 verification and `processed_events` deduplication
4. Branch, commit, PR, review, CI check, merge, and deployment linking
5. Suggested task status transitions (never assuming merged code equals verified production delivery)
