-- Consumatore analitico del bus: ogni topic entra da una tabella Kafka e una vista materializzata lo scrive in una tabella MergeTree.
CREATE DATABASE IF NOT EXISTS lab;

CREATE TABLE IF NOT EXISTS lab.auctions
(
    request_id String, tid String, exchange LowCardinality(String), site LowCardinality(String),
    slot LowCardinality(String), size LowCardinality(String), user_id String, floor Float64,
    auction_type UInt8, sold Bool, winner_dsp LowCardinality(String), winner_campaign LowCardinality(String),
    deal_id String, clearing_price Float64, latency_ms Float64, asked UInt16, answered UInt16, late UInt16,
    at DateTime64(3, 'UTC')
)
ENGINE = MergeTree ORDER BY (at, request_id);

CREATE TABLE IF NOT EXISTS lab.auctions_queue AS lab.auctions
ENGINE = Kafka SETTINGS
    kafka_broker_list = 'redpanda:9092', kafka_topic_list = 'auction.events',
    kafka_group_name = 'clickhouse-auctions', kafka_format = 'JSONEachRow',
    kafka_skip_broken_messages = 100, input_format_skip_unknown_fields = 1,
    date_time_input_format = 'best_effort';

CREATE MATERIALIZED VIEW IF NOT EXISTS lab.auctions_mv TO lab.auctions AS SELECT * FROM lab.auctions_queue;

CREATE TABLE IF NOT EXISTS lab.decisions
(
    tid String, mode LowCardinality(String), site LowCardinality(String), slot LowCardinality(String),
    size LowCardinality(String), user_id String, consent Bool, section LowCardinality(String), sold Bool,
    winner_ssp LowCardinality(String), winner_dsp LowCardinality(String), winner_campaign LowCardinality(String),
    deal_id String, net_price Float64, gross_price Float64, latency_ms Float64, at DateTime64(3, 'UTC')
)
ENGINE = MergeTree ORDER BY (at, tid);

CREATE TABLE IF NOT EXISTS lab.decisions_queue AS lab.decisions
ENGINE = Kafka SETTINGS
    kafka_broker_list = 'redpanda:9092', kafka_topic_list = 'ad.decisions',
    kafka_group_name = 'clickhouse-decisions', kafka_format = 'JSONEachRow',
    kafka_skip_broken_messages = 100, input_format_skip_unknown_fields = 1,
    date_time_input_format = 'best_effort';

CREATE MATERIALIZED VIEW IF NOT EXISTS lab.decisions_mv TO lab.decisions AS SELECT * FROM lab.decisions_queue;

CREATE TABLE IF NOT EXISTS lab.events
(
    tid String, type LowCardinality(String), user_id String, measurable Bool, ssp LowCardinality(String),
    dsp LowCardinality(String), campaign LowCardinality(String), slot LowCardinality(String), gross Float64,
    at DateTime64(3, 'UTC')
)
ENGINE = ReplacingMergeTree ORDER BY (tid, type);

CREATE TABLE IF NOT EXISTS lab.events_queue AS lab.events
ENGINE = Kafka SETTINGS
    kafka_broker_list = 'redpanda:9092', kafka_topic_list = 'ad.events',
    kafka_group_name = 'clickhouse-events', kafka_format = 'JSONEachRow',
    kafka_skip_broken_messages = 100, input_format_skip_unknown_fields = 1,
    date_time_input_format = 'best_effort';

CREATE MATERIALIZED VIEW IF NOT EXISTS lab.events_mv TO lab.events AS SELECT * FROM lab.events_queue;

CREATE TABLE IF NOT EXISTS lab.fraud_alerts
(
    id String, rule LowCardinality(String), user_id String, tid String, type LowCardinality(String),
    ssp LowCardinality(String), dsp LowCardinality(String), campaign LowCardinality(String), gross Float64,
    event_at DateTime64(3, 'UTC'), detected_at DateTime64(3, 'UTC')
)
ENGINE = ReplacingMergeTree(detected_at) ORDER BY id;

CREATE TABLE IF NOT EXISTS lab.fraud_alerts_queue AS lab.fraud_alerts
ENGINE = Kafka SETTINGS
    kafka_broker_list = 'redpanda:9092', kafka_topic_list = 'fraud.alerts',
    kafka_group_name = 'clickhouse-fraud', kafka_format = 'JSONEachRow',
    kafka_skip_broken_messages = 100, input_format_skip_unknown_fields = 1,
    date_time_input_format = 'best_effort';

CREATE MATERIALIZED VIEW IF NOT EXISTS lab.fraud_alerts_mv TO lab.fraud_alerts AS SELECT * FROM lab.fraud_alerts_queue;

CREATE VIEW IF NOT EXISTS lab.ivt_by_campaign AS
SELECT
    e.campaign AS campaign,
    countIf(e.type = 'imp') AS impressions,
    countIf(e.type = 'click') AS clicks,
    round(sumIf(e.gross, e.type = 'imp') / 1000, 4) AS billed_eur,
    countIf(e.type = 'imp' AND a.id != '') AS invalid_impressions,
    countIf(e.type = 'click' AND a.id != '') AS invalid_clicks,
    round(sumIf(e.gross, e.type = 'imp' AND a.id != '') / 1000, 4) AS invalid_eur
FROM lab.events AS e FINAL
LEFT JOIN (SELECT id FROM lab.fraud_alerts FINAL) AS a ON a.id = concat(e.tid, ':', e.type)
GROUP BY campaign;
