package com.urlshortener.analytics.dto;

import java.util.List;
import java.util.Map;

public record StatsResponse(
                String shortCode,
                long totalClicks,
                long uniqueIps,
                Map<String, Long> clicksByCountry,
                List<Map<String, Object>> clicksByDay,
                List<Map<String, Object>> topReferrers) {
}
