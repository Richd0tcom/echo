
from typing import List, Optional
from pydantic import BaseModel, Field, field_validator


class PostIn(BaseModel):
    post_id: str
    text: str
    upvotes: int = 0
    thread_title: Optional[str] = ""

    @field_validator("text")
    @classmethod
    def truncate_text(cls, v: str) -> str:
        return v[:600] if v else v


class AnalyzeRequest(BaseModel):
    posts: List[PostIn]

    @field_validator("posts")
    @classmethod
    def enforce_batch_cap(cls, v: List[PostIn]) -> List[PostIn]:
        if len(v) > 15:
            raise ValueError(
                f"Batch size {len(v)} exceeds max of 15. "
                "Split into smaller micro-batches on the sender side."
            )
        return v



class GeminiAnalysis(BaseModel):
    sentiment_score: int = Field(
        ge=0, le=100,
        description="0=very negative, 50=neutral, 100=very positive"
    )
    joy: float = Field(ge=0.0, le=1.0)
    anger: float = Field(ge=0.0, le=1.0)
    fear: float = Field(ge=0.0, le=1.0)
    sadness: float = Field(ge=0.0, le=1.0)
    is_sarcastic: bool
    is_potential_bot: bool
    language: str = Field(description="ISO-ish language name, e.g. 'English', 'Pidgin', 'Spanish'")



class PostResult(BaseModel):
    post_id: str
    sentiment_score: int
    joy: float
    anger: float
    fear: float
    sadness: float
    is_sarcastic: bool
    is_potential_bot: bool
    language: str


class AnalyzeResponse(BaseModel):
    results: List[PostResult]
