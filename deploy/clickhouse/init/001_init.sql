CREATE TABLE IF NOT EXISTS events (
    project_id   String,
    event_name   String,
    timestamp    DateTime64(3),
    anonymous_id String,
    user_id      String,
    url          String,
    referrer     String,
    user_agent   String,
    properties   String
) ENGINE = MergeTree()
ORDER BY (project_id, event_name, timestamp);
