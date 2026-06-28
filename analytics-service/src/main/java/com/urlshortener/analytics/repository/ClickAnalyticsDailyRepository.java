package com.urlshortener.analytics.repository;

import com.urlshortener.analytics.model.ClickAnalyticsDaily;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.stereotype.Repository;

import java.time.LocalDate;
import java.util.List;

@Repository
public interface ClickAnalyticsDailyRepository extends JpaRepository<ClickAnalyticsDaily, Long> {
    List<ClickAnalyticsDaily> findByShortCode(String shortCode);

    @Query("SELECT c FROM ClickAnalyticsDaily c WHERE c.shortCode = ?1 AND c.clickDate >= ?2")
    List<ClickAnalyticsDaily> findRecentByShortCode(String shortCode, LocalDate since);
}
