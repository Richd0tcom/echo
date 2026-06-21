import asyncio
import logging
from concurrent.futures import ThreadPoolExecutor

from google import genai
from google.genai import types

from config import settings
from models import GeminiAnalysis, PostIn, PostResult

logger = logging.getLogger("sentiment_service.gemini_client")


_executor = ThreadPoolExecutor(max_workers=settings.executor_max_workers)

_client = genai.Client(api_key=settings.gemini_api_key) if settings.gemini_api_key else None

_PROMPT_TEMPLATE = """You are a social-media sentiment and authenticity analyst.

Analyze the following Reddit post and return your analysis using the provided schema.

Thread title: {thread_title}
Upvotes: {upvotes}
Post text: {text}

Guidance:
- sentiment_score: 0 (very negative) to 100 (very positive), 50 = neutral.
- joy, anger, fear, sadness: independent probability-like scores from 0.0 to 1.0
  (they do not need to sum to 1).
- is_sarcastic: true if there is contextual inversion, irony, or double meaning.
- is_potential_bot: true if the text shows signs of being a bot, copy-paste spam,
  or unnatural/templated phrasing.
- language: the primary language or dialect/slang variant of the text
  (e.g. "English", "Nigerian Pidgin", "Spanish", "Spanglish").
- Handle slang, regional expressions, and informal web language naturally.
"""


def _call_gemini_sync(post: PostIn) -> GeminiAnalysis:
    
    prompt = _PROMPT_TEMPLATE.format(
        thread_title=post.thread_title or "(none)",
        upvotes=post.upvotes,
        text=post.text,
    )

    response = _client.models.generate_content(
        model=settings.gemini_model,
        contents=prompt,
        config=types.GenerateContentConfig(
            response_mime_type="application/json",
            response_schema=GeminiAnalysis,
            temperature=0.2,
        ),
    )

    
    if response.parsed is not None:
        return response.parsed
    return GeminiAnalysis.model_validate_json(response.text)


def _neutral_fallback(reason: str) -> GeminiAnalysis:
    """Safe, demo-proof default when a single post's analysis fails."""
    logger.warning("Falling back to neutral result: %s", reason)
    return GeminiAnalysis(
        sentiment_score=50,
        joy=0.0,
        anger=0.0,
        fear=0.0,
        sadness=0.0,
        is_sarcastic=False,
        is_potential_bot=False,
        language="unknown",
    )


async def analyze_post(post: PostIn) -> PostResult:
   
    if settings.use_mock_mode or _client is None:
        analysis = _mock_analysis(post)
        return PostResult(post_id=post.post_id, **analysis.model_dump())

    loop = asyncio.get_running_loop()
    last_error: Exception | None = None

    for attempt in range(1, settings.gemini_max_retries + 2):  # initial try + retries
        try:
            analysis = await asyncio.wait_for(
                loop.run_in_executor(_executor, _call_gemini_sync, post),
                timeout=settings.gemini_timeout_seconds,
            )
            return PostResult(post_id=post.post_id, **analysis.model_dump())

        except asyncio.TimeoutError:
            last_error = TimeoutError(f"Gemini call timed out (attempt {attempt})")
            logger.warning("post_id=%s timeout on attempt %d", post.post_id, attempt)

        except Exception as exc:  
            last_error = exc
            logger.warning("post_id=%s error on attempt %d: %s", post.post_id, attempt, exc)

        if attempt <= settings.gemini_max_retries:
            await asyncio.sleep(0.5 * attempt)  

    
    analysis = _neutral_fallback(str(last_error))
    return PostResult(post_id=post.post_id, **analysis.model_dump())


def _mock_analysis(post: PostIn) -> GeminiAnalysis:
    """
    Deterministic offline fallback used when MOCK = true, or when no
    API key is configured.
    """
    text_lower = (post.text or "").lower()
    score = 50
    if any(w in text_lower for w in ("love", "great", "amazing", "good", "awesome", "interesting")):
        score = 80
    elif any(w in text_lower for w in ("hate", "terrible", "bad", "worst")):
        score = 20

    return GeminiAnalysis(
        sentiment_score=score,
        joy=0.6 if score > 60 else 0.1,
        anger=0.6 if score < 40 else 0.1,
        fear=0.1,
        sadness=0.2 if score < 40 else 0.05,
        is_sarcastic=False,
        is_potential_bot=len(set(text_lower.split())) < max(3, len(text_lower.split()) // 4),
        language="English (mock)",
    )
