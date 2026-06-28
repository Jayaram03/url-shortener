CREATE TABLE IF NOT EXISTS urls (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(16) UNIQUE NOT NULL,
    long_url TEXT NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NULL,
    click_count BIGINT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code);
CREATE INDEX IF NOT EXISTS idx_urls_expires_at ON urls(expires_at);

CREATE TABLE IF NOT EXISTS click_analytics_daily (
    short_code VARCHAR(16) NOT NULL,
    click_date DATE NOT NULL,
    country VARCHAR(8) NOT NULL,
    click_count BIGINT NOT NULL DEFAULT 0,
    unique_ips BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (short_code, click_date, country)
);

CREATE TABLE IF NOT EXISTS click_referrers_daily (
    short_code VARCHAR(16) NOT NULL,
    click_date DATE NOT NULL,
    referrer TEXT NOT NULL,
    click_count BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (short_code, click_date, referrer)
);

CREATE TABLE IF NOT EXISTS click_unique_ip_daily (
    short_code VARCHAR(16) NOT NULL,
    click_date DATE NOT NULL,
    ip VARCHAR(64) NOT NULL,
    PRIMARY KEY (short_code, click_date, ip)
);

CREATE TABLE IF NOT EXISTS processed_click_events (
    event_id VARCHAR(64) PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
