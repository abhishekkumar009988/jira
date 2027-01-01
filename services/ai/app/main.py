"""ProjectOS AI Service FastAPI entrypoint."""

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from app.api.routes import router
from app.configuration.settings import get_settings

settings = get_settings()

app = FastAPI(
    title="ProjectOS AI Service",
    version=settings.service_version,
    description="Phase 2 AI service foundation. Provider is disabled by default; PII redaction is active.",
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.cors_origins,
    allow_credentials=False,
    allow_methods=["GET", "POST"],
    allow_headers=["Content-Type", "X-Request-Id"],
)

app.include_router(router)
