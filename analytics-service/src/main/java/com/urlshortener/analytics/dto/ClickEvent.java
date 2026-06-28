package com.urlshortener.analytics.dto;

import java.time.Instant;

public record ClickEvent(
                String eventId,
                String shortCode,
                String longUrl,
                String userAgent,
                String ip,
                String country,
                Instant timestamp,
                String referrer) {
}
