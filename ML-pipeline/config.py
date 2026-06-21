

import os
from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    # Gemini
    gemini_api_key: str = os.getenv("GEMINI_API_KEY", "")
    gemini_model: str = "gemini-flash-latest"

    host: str = "0.0.0.0"
    port: int = 8000

   
    max_batch_size: int = 15          
    text_char_limit: int = 1000         
    gemini_timeout_seconds: float = 6.0   
    gemini_max_retries: int = 2
    executor_max_workers: int = 10     

    # Fallback mock mode: if True, NEVER calls the real Gemini API.
    # Flip this via env var instantly if Wi-Fi/power dies mid-demo.
    use_mock_mode: bool = os.getenv("USE_MOCK_MODE", "false").lower() == "true"

    class Config:
        env_file = ".env"


settings = Settings()
