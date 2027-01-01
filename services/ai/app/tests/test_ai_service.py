from fastapi.testclient import TestClient
from app.main import app
from app.redaction.sanitizer import redact_text

client = TestClient(app)


def test_health_ready_without_provider() -> None:
    res = client.get("/health/ready")
    assert res.status_code == 200
    body = res.json()
    assert body["status"] == "ok"
    assert body["provider"] == "disabled"
    assert body["localOnlyPolicy"] is True


def test_redact_all_sensitive_categories() -> None:
    sample = (
        "PAN ABCDE1234F Aadhaar 1234 5678 9012 password=MySecretPassword! "
        "api_key=sk-1234567890abcdef1234 Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9 "
        "email john.doe@example.com phone +91 9876543210"
    )
    result = redact_text(sample)
    for forbidden in [
        "ABCDE1234F",
        "1234 5678 9012",
        "MySecretPassword",
        "sk-1234567890abcdef1234",
        "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
        "john.doe@example.com",
        "9876543210",
    ]:
        assert forbidden not in result.sanitized_text, f"leaked {forbidden}"
    assert result.contains_sensitive_document_id is True
    assert {"PAN", "AADHAAR", "EMAIL", "PHONE"}.issubset(set(result.redacted_categories))


def test_redact_preview_endpoint_blocks_external_transmission() -> None:
    res = client.post("/v1/redact/preview", json={"text": "Synthetic Aadhaar 9999 8888 7777"})
    assert res.status_code == 200
    body = res.json()
    assert "9999 8888 7777" not in body["sanitizedText"]
    assert body["containsSensitiveDocumentId"] is True
    assert body["externalTransmissionBlocked"] is True


def test_explain_error_returns_503_when_disabled() -> None:
    res = client.post(
        "/v1/assist/explain-error",
        json={
            "organizationId": "org-1",
            "workItemKey": "STAR-501",
            "errorSummary": "Extraction failed on synthetic PAN ABCDE1234F",
            "documentSensitivity": "restricted_local_only",
        },
    )
    assert res.status_code == 503
    detail = res.json()["detail"]
    assert detail["code"] == "AI_PROVIDER_DISABLED"
    assert detail["containsSensitiveDocumentId"] is True


def test_explain_error_validates_payload_schema() -> None:
    res = client.post("/v1/assist/explain-error", json={"workItemKey": "STAR-501"})
    assert res.status_code == 422


def test_contracts_endpoint_lists_disabled_future_endpoints() -> None:
    res = client.get("/v1/contracts")
    assert res.status_code == 200
    names = {c["name"] for c in res.json()}
    assert {"redact_preview", "explain_error", "executive_briefing", "duplicate_bug_detection"}.issubset(names)
