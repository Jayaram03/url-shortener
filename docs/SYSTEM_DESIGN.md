# SYSTEM DESIGN

## Assumptions
- Total URLs stored: 100M
- Redirect traffic: 1B/day
- New URLs: 10M/month

## Capacity math

### Redirect RPS
- Average RPS: $\frac{1,000,000,000}{86,400} \approx 11,574$
- Peak factor assumed: $2.5\times$
- Peak RPS: $\approx 28,935$

### Read/write ratio
- Reads/day: 1,000,000,000
- Writes/day: $\frac{10,000,000}{30} \approx 333,333$
- Ratio: $\approx 3000:1$

### Storage (5 years)
- New URLs in 5 years: $10,000,000 \times 12 \times 5 = 600,000,000$
- Assume 250 bytes logical row average including indexes/metadata
- Storage: $600,000,000 \times 250 \approx 150,000,000,000$ bytes ($\sim 140$ GiB)
- Plan for headroom: 300+ GiB PostgreSQL volume

### Redis hot-cache sizing
- Cache top 20% hot URLs of 100M = 20M keys
- Assume 180 bytes per cached item (key + value + overhead)
- Memory: $20,000,000 \times 180 \approx 3.6$ GB
- Add fragmentation/headroom: 6-8 GB Redis target

### Kafka throughput
- Click events roughly equal redirect volume: 1B/day
- Events/sec avg: $\approx 11,574$
- If each event ~250 bytes JSON: throughput $\approx 2.9$ MB/s average
- Peak 2.5x: $\approx 7.2$ MB/s

## CAP trade-offs
- Redirect path prioritizes availability and partition tolerance (AP leaning) with cache-aside.
- If Redis is stale, user may get an old destination briefly, but service stays up.
- Source of truth remains PostgreSQL; cache TTL and cleanup reduce staleness windows.
- Analytics is eventual-consistent by design via Kafka.
