"""Typed Pydantic schemas for future ProjectOS AI capabilities."""

from __future__ import annotations

from typing import Literal
from pydantic import BaseModel, Field


class HealthResponse(BaseModel):
    status: Literal["ok", "degraded", "unavailable"]
    service: str
    version: str
    environment: str
    provider: str
    localOnlyPolicy: bool


class RedactPreviewRequest(BaseModel):
    text: str = Field(min_length=1, max_length=20000)


class RedactPreviewResponse(BaseModel):
    sanitizedText: str
    redactedCategories: list[str]
    redactionCount: int
    containsSensitiveDocumentId: bool
    externalTransmissionBlocked: bool


class ErrorExplainRequest(BaseModel):
    organizationId: str = Field(min_length=1)
    workItemKey: str | None = None
    errorSummary: str = Field(min_length=1, max_length=4000)
    sanitizedStackTrace: str = Field(default="", max_length=16000)
    documentSensitivity: Literal["public", "internal", "restricted_local_only"] = "internal"


class ErrorExplainResponse(BaseModel):
    status: Literal["disabled", "completed"]
    provider: str
    confirmedFacts: list[str]
    possibleRootCauses: list[str]
    suggestedFixes: list[str]
    verificationRequired: bool = True
    disclaimer: str


class ContractDescriptor(BaseModel):
    name: str
    endpoint: str
    method: Literal["POST", "GET"]
    phase: str
    status: Literal["active", "contract_only_disabled"]
    requiresRedaction: bool
    blocksRestrictedLocalOnly: bool
