package com.urlshortener.analytics.model;

import jakarta.persistence.*;
import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;
import java.time.LocalDate;

@Entity
@Table(name = "click_analytics_daily")
@Data
@NoArgsConstructor
@AllArgsConstructor
public class ClickAnalyticsDaily {
    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(nullable = false)
    private String shortCode;

    @Column(nullable = false)
    private LocalDate clickDate;

    @Column(nullable = false)
    private String country;

    @Column(nullable = false)
    private Long clickCount = 0L;

    @Column(nullable = false)
    private Long uniqueIps = 0L;
}
