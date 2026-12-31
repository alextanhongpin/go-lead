-- migrate:up
CREATE TABLE app.lead_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    lead_id BIGINT NOT NULL REFERENCES app.leads (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT lead_events_kind_check CHECK (kind IN ('created', 'submitted', 'status', 'note', 'call', 'email', 'meeting')),
    CONSTRAINT lead_events_body_length_check CHECK (char_length(body) <= 6000)
);

CREATE INDEX lead_events_lead_id_id_idx ON app.lead_events (lead_id, id);


-- migrate:down
DROP TABLE app.lead_events;
