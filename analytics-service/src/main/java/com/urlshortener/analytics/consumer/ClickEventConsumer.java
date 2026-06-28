package com.urlshortener.analytics.consumer;

import com.urlshortener.analytics.dto.ClickEvent;
import com.urlshortener.analytics.service.AnalyticsService;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.kafka.support.Acknowledgment;
import org.springframework.stereotype.Component;

@Component
public class ClickEventConsumer {

    private final AnalyticsService analyticsService;

    public ClickEventConsumer(AnalyticsService analyticsService) {
        this.analyticsService = analyticsService;
    }

    @KafkaListener(
            topics = "${app.kafka.topic-clicks}",
            containerFactory = "clickKafkaListenerContainerFactory",
            groupId = "analytics-group"
    )
    public void consume(ClickEvent event, Acknowledgment acknowledgment) {
        analyticsService.processClickEvent(event);
        acknowledgment.acknowledge();
    }
}
