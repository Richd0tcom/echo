-- +goose Up
-- Enable extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "timescaledb";


CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    company_name VARCHAR(255),
    phone VARCHAR(50),
    plan VARCHAR(50) NOT NULL DEFAULT 'free', 
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);


CREATE TABLE brands (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    keywords JSONB NOT NULL DEFAULT '[]', -- ["nike", "nike shoes", "@nike"]
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_brands_user_id ON brands(user_id);

-- Mentions table (raw social media data)
CREATE TABLE mentions (
    id UUID DEFAULT uuid_generate_v4(),
    brand_id UUID NOT NULL REFERENCES brands(id) ON DELETE CASCADE,
    source VARCHAR(50) NOT NULL, -- twitter, reddit, tiktok, youtube, news
    source_id VARCHAR(255) NOT NULL, -- platform-specific ID
    author VARCHAR(255),
    content TEXT NOT NULL,
    url TEXT,
    engagement_score INTEGER DEFAULT 0, -- likes + shares + comments
    posted_at TIMESTAMPTZ NOT NULL,
    collected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id, collected_at)
);

-- Convert mentions to hypertable for time-series queries
SELECT create_hypertable('mentions', 'collected_at');

CREATE INDEX idx_mentions_brand_id ON mentions(brand_id, collected_at DESC);
CREATE INDEX idx_mentions_source ON mentions(source);
CREATE INDEX idx_mentions_source_id ON mentions(source, source_id);

-- Sentiment analysis results
CREATE TABLE sentiments (
    id UUID DEFAULT uuid_generate_v4(),
    mention_id UUID NOT NULL ,
    score DECIMAL(5,2) NOT NULL CHECK (score >= 0 AND score <= 100), -- 0-100
    emotions JSONB, -- {"joy": 0.3, "anger": 0.1, "sadness": 0.05}
    is_sarcastic BOOLEAN DEFAULT false,
    confidence DECIMAL(5,2) NOT NULL, -- ML model confidence
    analyzed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id, analyzed_at)
);

-- Convert to hypertable
SELECT create_hypertable('sentiments', 'analyzed_at');

CREATE INDEX idx_sentiments_mention_id ON sentiments(mention_id);
CREATE INDEX idx_sentiments_score ON sentiments(score);

-- Aggregated sentiment snapshots for dashboard 
CREATE TABLE sentiment_snapshots (
    id UUID DEFAULT uuid_generate_v4(),
    brand_id UUID NOT NULL REFERENCES brands(id) ON DELETE CASCADE,
    avg_score DECIMAL(5,2) NOT NULL,
    mention_count INTEGER NOT NULL,
    positive_count INTEGER NOT NULL,
    neutral_count INTEGER NOT NULL,
    negative_count INTEGER NOT NULL,
    top_keywords JSONB, -- {"word": count}
    snapshot_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id, snapshot_time)
);

-- Convert to hypertable
SELECT create_hypertable('sentiment_snapshots', 'snapshot_time');

CREATE INDEX idx_snapshots_brand_id ON sentiment_snapshots(brand_id, snapshot_time DESC);

-- Alerts configuration
CREATE TABLE alert_configs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    brand_id UUID NOT NULL REFERENCES brands(id) ON DELETE CASCADE,
    threshold_drop DECIMAL(5,2) NOT NULL DEFAULT 15.0, -- Alert if score drops by X points
    time_window_minutes INTEGER NOT NULL DEFAULT 60, -- Within X minutes
    is_active BOOLEAN NOT NULL DEFAULT true,
    notification_channels JSONB NOT NULL DEFAULT '["email", "push","in-app"]', -- email, sms, push, webhook
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_alert_configs_brand_id ON alert_configs(brand_id);

-- Alert history
CREATE TABLE alerts (
    id UUID DEFAULT uuid_generate_v4(),
    brand_id UUID NOT NULL REFERENCES brands(id) ON DELETE CASCADE,
    alert_type VARCHAR(50) NOT NULL, -- crisis, spike, drop
    severity VARCHAR(20) NOT NULL, -- low, medium, high, critical
    message TEXT NOT NULL,
    score_before DECIMAL(5,2),
    score_after DECIMAL(5,2),
    mention_ids UUID[] NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id, triggered_at)
);

-- Convert to hypertable
SELECT create_hypertable('alerts', 'triggered_at');

CREATE INDEX idx_alerts_brand_id ON alerts(brand_id, triggered_at DESC);
CREATE INDEX idx_alerts_is_read ON alerts(is_read);

-- Product notifications using keyword matching
CREATE TABLE product_keywords (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    keyword JSONB NOT NULL DEFAULT '[]', -- "baker in Uyo"
    location VARCHAR(255), 
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_product_keywords_user_id ON product_keywords(user_id);


CREATE TABLE product_matches (
    id UUID DEFAULT uuid_generate_v4(),
    product_keyword_id UUID NOT NULL REFERENCES product_keywords(id) ON DELETE CASCADE,
    mention_id UUID NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    matched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id, matched_at)
);


SELECT create_hypertable('product_matches', 'matched_at');

CREATE INDEX idx_product_matches_keyword_id ON product_matches(product_keyword_id, matched_at DESC);




-- +goose Down
DROP TABLE IF EXISTS product_matches CASCADE;
DROP TABLE IF EXISTS product_keywords CASCADE;
DROP TABLE IF EXISTS alerts CASCADE;
DROP TABLE IF EXISTS alert_configs CASCADE;
DROP TABLE IF EXISTS sentiment_snapshots CASCADE;
DROP TABLE IF EXISTS sentiments CASCADE;
DROP TABLE IF EXISTS mentions CASCADE;
DROP TABLE IF EXISTS brands CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP EXTENSION IF EXISTS timescaledb;
DROP EXTENSION IF EXISTS "uuid-ossp";