"""API routes for ProjectOS AI service foundation."""

from __future__ import annotations

from fastapi import APIRouter, HTTPException, status

from app.configuration.settings import get_settings
from app.providers.base import build_provider
from app.redaction.sanitizer import redact_text
from app.schemas.contracts import (
    ContractDescriptor,
    ErrorExplainRequest,
    ErrorExplainResponse,
    HealthResponse,
    RedactPreviewRequest,
    RedactPreviewResponse,
)

router = APIRouter()


@router.get("/health/live", response_model=HealthResponse, tags=["Health"])
def health_live() -> HealthResponse:
    settings = get_settings()
    provider = build_provider(settings.ai_provider)
    return HealthResponse(
        status="ok",
        service=settings.service_name,
        version=settings.service_version,
        environment=settings.app_env,
        provider=provider.name,
        localOnlyPolicy=settings.ai_local_only_policy,
    )


@router.get("/health/ready", response_model=HealthResponse, tags=["Health"])
def health_ready() -> HealthResponse:
    # Service is intentionally ready even when AI_PROVIDER=disabled.
    return health_live()


@router.get("/v1/contracts", response_model=list[ContractDescriptor], tags=["Contracts"])
def list_contracts() -> list[ContractDescriptor]:
    return [
        ContractDescriptor(
            name="redact_preview",
            endpoint="/v1/redact/preview",
            method="POST",
            phase="Phase 2",
            status="active",
            requiresRedaction=True,
            blocksRestrictedLocalOnly=True,
        ),
        ContractDescriptor(
            name="explain_error",
            endpoint="/v1/assist/explain-error",
            method="POST",
            phase="Phase 9",
            status="contract_only_disabled",
            requiresRedaction=True,
            blocksRestrictedLocalOnly=True,
        ),
        ContractDescriptor(
            name="executive_briefing",
            endpoint="/v1/assist/executive-briefing",
            method="POST",
            phase="Phase 7/9",
            status="contract_only_disabled",
            requiresRedaction=True,
            blocksRestrictedLocalOnly=True,
        ),
        ContractDescriptor(
            name="duplicate_bug_detection",
            endpoint="/v1/assist/duplicate-bugs",
            method="POST",
            phase="Phase 9",
            status="contract_only_disabled",
            requiresRedaction=True,
            blocksRestrictedLocalOnly=True,
        ),
    ]


@router.post("/v1/redact/preview", response_model=RedactPreviewResponse, tags=["Privacy"])
def preview_redaction(payload: RedactPreviewRequest) -> RedactPreviewResponse:
    settings = get_settings()
    result = redact_text(payload.text)
    return RedactPreviewResponse(
        sanitizedText=result.sanitized_text,
        redactedCategories=result.redacted_categories,
        redactionCount=result.redaction_count,
        containsSensitiveDocumentId=result.contains_sensitive_document_id,
        externalTransmissionBlocked=settings.ai_local_only_policy or result.contains_sensitive_document_id,
    )


@router.post("/v1/assist/explain-error", response_model=ErrorExplainResponse, tags=["AI (Disabled in Phase 2)"])
def explain_error(payload: ErrorExplainRequest) -> ErrorExplainResponse:
    settings = get_settings()
    provider = build_provider(settings.ai_provider)
    sanitized = redact_text(payload.errorSummary + "\n" + payload.sanitizedStackTrace)

    if payload.documentSensitivity == "restricted_local_only" and not provider.is_local:
        raise HTTPException(
            status_code=status.HTTP_403_FORBIDDEN,
            detail={
                "code": "LOCAL_ONLY_POLICY_VIOLATION",
                "message": "Restricted local-only documents cannot be sent to external AI providers.",
            },
        )

    if not provider.enabled:
        raise HTTPException(
            status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
            detail={
                "code": "AI_PROVIDER_DISABLED",
                "message": "AI provider is disabled by default in Phase 2. No external request was made.",
                "redactedCategories": sanitized.redacted_categories,
                "containsSensitiveDocumentId": sanitized.contains_sensitive_document_id,
            },
        )

    raise HTTPException(status_code=status.HTTP_501_NOT_IMPLEMENTED, detail={"code": "NOT_IMPLEMENTED"})
