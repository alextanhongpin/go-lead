-- migrate:up
-- What a visitor can choose from on the form's page. Empty: the form does not ask.
ALTER TABLE app.forms
    ADD COLUMN services TEXT[] NOT NULL DEFAULT '{}',
    ADD CONSTRAINT forms_services_count_check CHECK (cardinality(services) <= 20);

-- The service that the lead is interested in.
ALTER TABLE app.leads
    ADD COLUMN service TEXT NOT NULL DEFAULT '',
    ADD CONSTRAINT leads_service_length_check CHECK (char_length(service) <= 100);

DROP TRIGGER update_form_timestamp ON app.forms;
CREATE TRIGGER update_form_timestamp
    BEFORE UPDATE OF name, headline, intro, button_label, thanks, ask_company, ask_title, ask_phone, ask_message, active, services ON app.forms
    FOR EACH ROW
    EXECUTE FUNCTION moddatetime('updated_at');


-- migrate:down
DROP TRIGGER update_form_timestamp ON app.forms;
CREATE TRIGGER update_form_timestamp
    BEFORE UPDATE OF name, headline, intro, button_label, thanks, ask_company, ask_title, ask_phone, ask_message, active ON app.forms
    FOR EACH ROW
    EXECUTE FUNCTION moddatetime('updated_at');
ALTER TABLE app.leads DROP COLUMN service;
ALTER TABLE app.forms DROP COLUMN services;
