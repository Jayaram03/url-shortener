package com.urlshortener.analytics.service;

import com.urlshortener.analytics.dto.ClickEvent;
import com.urlshortener.analytics.dto.StatsResponse;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.sql.Date;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

@Service
public class AnalyticsService {

        private final JdbcTemplate jdbcTemplate;

        public AnalyticsService(JdbcTemplate jdbcTemplate) {
                this.jdbcTemplate = jdbcTemplate;
        }

        @Transactional
        public void processClickEvent(ClickEvent event) {
                int inserted = jdbcTemplate.update(
                                "INSERT INTO processed_click_events(event_id) VALUES (?) ON CONFLICT DO NOTHING",
                                event.eventId());
                if (inserted == 0) {
                        return;
                }

                LocalDate clickDate = event.timestamp().atZone(ZoneOffset.UTC).toLocalDate();
                String country = event.country() == null || event.country().isBlank() ? "unknown" : event.country();
                String referrer = event.referrer() == null || event.referrer().isBlank() ? "direct" : event.referrer();

                jdbcTemplate.update(
                                """
                                                INSERT INTO click_analytics_daily(short_code, click_date, country, click_count, unique_ips)
                                                VALUES (?, ?, ?, 1, 0)
                                                ON CONFLICT (short_code, click_date, country)
                                                DO UPDATE SET click_count = click_analytics_daily.click_count + 1
                                                """,
                                event.shortCode(), Date.valueOf(clickDate), country);

                jdbcTemplate.update(
                                """
                                                INSERT INTO click_referrers_daily(short_code, click_date, referrer, click_count)
                                                VALUES (?, ?, ?, 1)
                                                ON CONFLICT (short_code, click_date, referrer)
                                                DO UPDATE SET click_count = click_referrers_daily.click_count + 1
                                                """,
                                event.shortCode(), Date.valueOf(clickDate), referrer);

                int uniqueInsert = jdbcTemplate.update(
                                """
                                                INSERT INTO click_unique_ip_daily(short_code, click_date, ip)
                                                VALUES (?, ?, ?)
                                                ON CONFLICT DO NOTHING
                                                """,
                                event.shortCode(), Date.valueOf(clickDate), event.ip());

                if (uniqueInsert > 0) {
                        jdbcTemplate.update(
                                        """
                                                        UPDATE click_analytics_daily
                                                        SET unique_ips = unique_ips + 1
                                                        WHERE short_code = ? AND click_date = ? AND country = ?
                                                        """,
                                        event.shortCode(), Date.valueOf(clickDate), country);
                }
        }

        public StatsResponse getStats(String shortCode) {
                Long totalClicks = jdbcTemplate.queryForObject(
                                "SELECT COALESCE(SUM(click_count), 0) FROM click_analytics_daily WHERE short_code = ?",
                                Long.class,
                                shortCode);

                Long uniqueIps = jdbcTemplate.queryForObject(
                                "SELECT COUNT(DISTINCT ip) FROM click_unique_ip_daily WHERE short_code = ?",
                                Long.class,
                                shortCode);

                Map<String, Long> clicksByCountry = new LinkedHashMap<>();
                List<Map<String, Object>> countryRows = jdbcTemplate.queryForList(
                                "SELECT country, COALESCE(SUM(click_count),0) AS count FROM click_analytics_daily WHERE short_code = ? GROUP BY country ORDER BY count DESC",
                                shortCode);
                for (Map<String, Object> row : countryRows) {
                        clicksByCountry.put(
                                        String.valueOf(row.get("country")),
                                        ((Number) row.get("count")).longValue());
                }

                List<Map<String, Object>> clicksByDay = jdbcTemplate.queryForList(
                                """
                                                SELECT click_date, COALESCE(SUM(click_count), 0) AS count
                                                FROM click_analytics_daily
                                                WHERE short_code = ?
                                                  AND click_date >= CURRENT_DATE - INTERVAL '30 days'
                                                GROUP BY click_date
                                                ORDER BY click_date ASC
                                                """,
                                shortCode);

                List<Map<String, Object>> topReferrers = jdbcTemplate.queryForList(
                                """
                                                SELECT referrer, COALESCE(SUM(click_count), 0) AS count
                                                FROM click_referrers_daily
                                                WHERE short_code = ?
                                                GROUP BY referrer
                                                ORDER BY count DESC
                                                LIMIT 5
                                                """,
                                shortCode);

                return new StatsResponse(
                                shortCode,
                                totalClicks == null ? 0 : totalClicks,
                                uniqueIps == null ? 0 : uniqueIps,
                                clicksByCountry,
                                clicksByDay,
                                topReferrers);
        }
}
