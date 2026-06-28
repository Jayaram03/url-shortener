package com.urlshortener.analytics.service;

import static org.junit.jupiter.api.Assertions.*;

import com.urlshortener.analytics.dto.ClickEvent;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.BeforeEach;
import org.mockito.Mock;
import org.mockito.MockitoAnnotations;
import org.springframework.jdbc.core.JdbcTemplate;

import java.time.Instant;

class AnalyticsServiceTest {

    @Mock
    private JdbcTemplate jdbcTemplate;

    private AnalyticsService analyticsService;

    @BeforeEach
    void setUp() {
        MockitoAnnotations.openMocks(this);
        analyticsService = new AnalyticsService(jdbcTemplate);
    }

    @Test
    void testProcessClickEvent() {
        ClickEvent event = new ClickEvent(
                "evt-123",
                "abc123",
                "https://example.com",
                "Mozilla/5.0",
                "192.168.1.1",
                "US",
                Instant.now(),
                "https://google.com");

        assertDoesNotThrow(() -> analyticsService.processClickEvent(event));
    }

    @Test
    void testProcessClickEventWithNullCountry() {
        ClickEvent event = new ClickEvent(
                "evt-124",
                "abc123",
                "https://example.com",
                "Mozilla/5.0",
                "192.168.1.1",
                null,
                Instant.now(),
                "direct");

        assertDoesNotThrow(() -> analyticsService.processClickEvent(event));
    }
}
