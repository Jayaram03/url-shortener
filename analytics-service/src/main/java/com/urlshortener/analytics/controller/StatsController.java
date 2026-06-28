package com.urlshortener.analytics.controller;

import com.urlshortener.analytics.dto.StatsResponse;
import com.urlshortener.analytics.service.AnalyticsService;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/stats")
public class StatsController {

    private final AnalyticsService analyticsService;

    public StatsController(AnalyticsService analyticsService) {
        this.analyticsService = analyticsService;
    }

    @GetMapping("/{shortCode}")
    public StatsResponse getStats(@PathVariable String shortCode) {
        return analyticsService.getStats(shortCode);
    }
}
