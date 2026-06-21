"""
FastAPI service: Real-Time Public Sentiment Analyst (Processing/ML Layer)

Run with:
    uvicorn main:app --host 0.0.0.0 --port 8000

Exposes:
    POST /analyze   - main contract endpoint
    GET  /health    - liveness check 
"""

import asyncio
import logging

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware

from config import settings
from gemini_client import analyze_post
from models import AnalyzeRequest, AnalyzeResponse, PostResult

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("sentiment_service.main")

app = FastAPI(title="Sentiment Analyst Api", version="1.0.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)


@app.get("/health")
async def health() -> dict:
    return {
        "status": "ok",
        "mock_mode": settings.use_mock_mode,
        "model": settings.gemini_model,
    }


@app.post("/analyze", response_model=AnalyzeResponse)
async def analyze(payload: AnalyzeRequest) -> AnalyzeResponse:
    if not payload.posts:
        raise HTTPException(status_code=400, detail="posts list is empty")

    logger.info("Received batch of %d posts", len(payload.posts))

    tasks = [analyze_post(post) for post in payload.posts]
    results: list[PostResult] = await asyncio.gather(*tasks)

    return AnalyzeResponse(results=results)


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(
        "main:app",
        host=settings.host,
        port=settings.port,
        reload=False,
    )
