package com.urlshortener.analytics.repository;

import com.urlshortener.analytics.model.URL;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

@Repository
public interface URLRepository extends JpaRepository<URL, Long> {
    URL findByShortCode(String shortCode);
}
