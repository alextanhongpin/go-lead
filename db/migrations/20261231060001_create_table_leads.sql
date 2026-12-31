-- migrate:up
CREATE TABLE app.leads (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    -- The capture form the lead came through; the lead outlives the form.
    form_id BIGINT REFERENCES app.forms (id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    company TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL,
    campaign TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'new',
    -- Estimated deal value in whole currency units.
    value BIGINT NOT NULL DEFAULT 0,
    -- Computed by domain.ScoreLead on every write; stored so lists can sort on it.
    score INTEGER NOT NULL DEFAULT 0,
    follow_up_on DATE,
    last_contacted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT leads_name_length_check CHECK (char_length(name) BETWEEN 1 AND 200),
    CONSTRAINT leads_text_length_check CHECK (
        char_length(email) <= 320
        AND char_length(company) <= 200
        AND char_length(title) <= 200
        AND char_length(phone) <= 50
        AND char_length(website) <= 500
        AND char_length(campaign) <= 200
        AND char_length(message) <= 5000
    ),
    CONSTRAINT leads_source_check CHECK (source IN ('form', 'import', 'referral', 'event', 'outbound', 'other')),
    CONSTRAINT leads_status_check CHECK (status IN ('new', 'contacted', 'qualified', 'proposal', 'won', 'lost')),
    CONSTRAINT leads_value_range_check CHECK (value BETWEEN 0 AND 1000000000000),
    CONSTRAINT leads_score_range_check CHECK (score BETWEEN 0 AND 100)
);

-- One lead per email address and owner; leads without an email are not deduplicated.
CREATE UNIQUE INDEX leads_owner_id_lower_email_key ON app.leads (owner_id, lower(email)) WHERE email <> '';
-- Lists: by recency, by score within a pipeline stage, and the follow-up queue.
CREATE INDEX leads_owner_id_id_idx ON app.leads (owner_id, id);
CREATE INDEX leads_owner_id_status_score_id_idx ON app.leads (owner_id, status, score, id);
CREATE INDEX leads_owner_id_follow_up_on_idx ON app.leads (owner_id, follow_up_on) WHERE follow_up_on IS NOT NULL;
-- The FK lookup used by ON DELETE SET NULL.
CREATE INDEX leads_form_id_idx ON app.leads (form_id) WHERE form_id IS NOT NULL;

CREATE TRIGGER update_lead_timestamp
    BEFORE UPDATE ON app.leads
    FOR EACH ROW
    EXECUTE FUNCTION moddatetime('updated_at');


-- migrate:down
DROP TABLE app.leads;
