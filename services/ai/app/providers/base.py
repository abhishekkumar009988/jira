"""Model-provider abstraction. Defaults to DisabledProvider with zero external calls."""

from __future__ import annotations

from typing import Protocol


class AIProvider(Protocol):
    name: str
    enabled: bool
    is_local: bool


class DisabledProvider:
    name = "disabled"
    enabled = False
    is_local = True


def build_provider(provider_name: str) -> AIProvider:
    normalized = provider_name.strip().lower()
    if normalized in {"", "disabled", "none"}:
        return DisabledProvider()
    # Future Phase 9: wire local Ollama / approved provider adapters behind explicit consent.
    return DisabledProvider()
