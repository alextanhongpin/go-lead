-- migrate:up
CREATE TABLE app.forms (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES app.users (id) ON DELETE CASCADE,
    -- Unguessable public identifier used in /f/{slug}.
    slug TEXT NOT NULL,
    name TEXT NOT NULL,
    headline TEXT NOT NULL,
    intro TEXT NOT NULL DEFAULT '',
    button_label TEXT NOT NULL,
    thanks TEXT NOT NULL,
    ask_company BOOLEAN NOT NULL DEFAULT true,
    ask_title BOOLEAN NOT NULL DEFAULT false,
    ask_phone BOOLEAN NOT NULL DEFAULT false,
    ask_message BOOLEAN NOT NULL DEFAULT true,
    active BOOLEAN NOT NULL DEFAULT true,
    views BIGINT NOT NULL DEFAULT 0,
    submissions BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT forms_slug_key UNIQUE (slug),
    CONSTRAINT forms_name_length_check CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT forms_copy_length_check CHECK (
        char_length(intro) <= 1000
        AND char_length(headline) BETWEEN 1 AND 200
        AND char_length(button_label) BETWEEN 1 AND 40
        AND char_length(thanks) BETWEEN 1 AND 500
    )
);

CREATE INDEX forms_owner_id_id_idx ON app.forms (owner_id, id);

-- Counting a view or a submission is not an edit, so it leaves updated_at alone.
CREATE TRIGGER update_form_timestamp
    BEFORE UPDATE OF name, headline, intro, button_label, thanks, ask_company, ask_title, ask_phone, ask_message, active ON app.forms
    FOR EACH ROW
    EXECUTE FUNCTION moddatetime('updated_at');


-- migrate:down
DROP TABLE app.forms;
