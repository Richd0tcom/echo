

## Setup

pip install -r ML-pipeline/requirements.txt


## Environment variables

Create a `.env` file with your APi key, Use variables as shown below and set MOCK to false for live demo:

GEMINI_API_KEY=your_real_key_here
USE_MOCK_MODE=false

## Running

python main.py
# or
uvicorn main:app --host 0.0.0.0 --port 8000

The service binds to `0.0.0.0:8000` by default 
## Endpoints

### `GET /health`
Quick liveness + mode check. out: -> json

{"status": "ok", "mock_mode": false, "model": "gemini-3.1-flash"}


### `POST /analyze`

Request: -> .json
{
  "posts": [
    {"post_id": "abc123", "text": "this product slaps fr fr", "upvotes": 42, "thread_title": "My experience"}
  ]
}


Response: -> .json
{
  "results": [
    {
      "post_id": "abc123",
      "sentiment_score": 78,
      "joy": 0.7,
      "anger": 0.05,
      "fear": 0.0,
      "sadness": 0.0,
      "is_sarcastic": false,
      "is_potential_bot": false,
      "language": "English (slang)"
    }
  ]
}
