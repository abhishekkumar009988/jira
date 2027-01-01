"""Privacy-preserving PII and secret redaction layer.

Sensitive identity documents (PAN, Aadhaar, insurance/customer records) and
credentials must never be transmitted to external AI providers.
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field

_PATTERNS: list[tuple[str, re.Pattern[str], str]] = [
    ("PAN", re.compile(r"\b[A-Z]{5}[0-9]{4}[A-Z]\b"), "[REDACTED_PAN]"),
    ("AADHAAR", re.compile(r"\b\d{4}[\s-]?\d{4}[\s-]?\d{4}\b"), "[REDACTED_AADHAAR]"),
    ("BEARER_TOKEN", re.compile(r"(?i)bearer\s+[a-z0-9._\-]{12,}"), "Bearer [REDACTED_TOKEN]"),
    ("API_KEY", re.compile(r"\b(?:sk|pk|ghp|gho|glpat|AKIA)[-_a-zA-Z0-9]{12,}\b"), "[REDACTED_SECRET]"),
    ("SECRET_ASSIGN", re.compile(r"(?i)(password|secret|api_key|token)\s*[:=]\s*['\"]?[^\s'\";,]{4,}['\"]?"), r"\1=[REDACTED]"),
    ("EMAIL", re.compile(r"\b[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}\b"), "[REDACTED_EMAIL]"),
    ("PHONE", re.compile(r"(?<!\d)(?:\+91[\s-]?)?[6-9]\d{9}(?!\d)"), "[REDACTED_PHONE]"),
]


@dataclass
class RedactionResult:
    sanitized_text: str
    redacted_categories: list[str] = field(default_factory=list)
    redaction_count: int = 0
    contains_sensitive_document_id: bool = False


def redact_text(text: str) -> RedactionResult:
    """Redact sensitive tokens and Indian/general PII identifiers."""
    sanitized = text
    categories: list[str] = []
    total = 0
    has_doc_id = False

    for name, pattern, replacement in _PATTERNS:
        sanitized, count = pattern.subn(replacement, sanitized)
        if count > 0:
            categories.append(name)
            total += count
            if name in {"PAN", "AADHAAR"}:
                has_doc_id = True

    return RedactionResult(
        sanitized_text=sanitized,
        redacted_categories=categories,
        redaction_count=total,
        contains_sensitive_document_id=has_doc_id,
    )
