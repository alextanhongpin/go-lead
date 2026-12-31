\restrict dbmate

-- Dumped from database version 18.7
-- Dumped by pg_dump version 18.7

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: app; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA app;


--
-- Name: moddatetime; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS moddatetime WITH SCHEMA public;


--
-- Name: EXTENSION moddatetime; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON EXTENSION moddatetime IS 'functions for tracking last modification time';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: forms; Type: TABLE; Schema: app; Owner: -
--

CREATE TABLE app.forms (
    id bigint NOT NULL,
    owner_id bigint NOT NULL,
    slug text NOT NULL,
    name text NOT NULL,
    headline text NOT NULL,
    intro text DEFAULT ''::text NOT NULL,
    button_label text NOT NULL,
    thanks text NOT NULL,
    ask_company boolean DEFAULT true NOT NULL,
    ask_title boolean DEFAULT false NOT NULL,
    ask_phone boolean DEFAULT false NOT NULL,
    ask_message boolean DEFAULT true NOT NULL,
    active boolean DEFAULT true NOT NULL,
    views bigint DEFAULT 0 NOT NULL,
    submissions bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    services text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT forms_copy_length_check CHECK (((char_length(intro) <= 1000) AND ((char_length(headline) >= 1) AND (char_length(headline) <= 200)) AND ((char_length(button_label) >= 1) AND (char_length(button_label) <= 40)) AND ((char_length(thanks) >= 1) AND (char_length(thanks) <= 500)))),
    CONSTRAINT forms_name_length_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 100))),
    CONSTRAINT forms_services_count_check CHECK ((cardinality(services) <= 20))
);


--
-- Name: forms_id_seq; Type: SEQUENCE; Schema: app; Owner: -
--

ALTER TABLE app.forms ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME app.forms_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: lead_events; Type: TABLE; Schema: app; Owner: -
--

CREATE TABLE app.lead_events (
    id bigint NOT NULL,
    lead_id bigint NOT NULL,
    kind text NOT NULL,
    body text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT lead_events_body_length_check CHECK ((char_length(body) <= 6000)),
    CONSTRAINT lead_events_kind_check CHECK ((kind = ANY (ARRAY['created'::text, 'submitted'::text, 'status'::text, 'note'::text, 'call'::text, 'email'::text, 'meeting'::text])))
);


--
-- Name: lead_events_id_seq; Type: SEQUENCE; Schema: app; Owner: -
--

ALTER TABLE app.lead_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME app.lead_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: leads; Type: TABLE; Schema: app; Owner: -
--

CREATE TABLE app.leads (
    id bigint NOT NULL,
    owner_id bigint NOT NULL,
    form_id bigint,
    name text NOT NULL,
    email text DEFAULT ''::text NOT NULL,
    company text DEFAULT ''::text NOT NULL,
    title text DEFAULT ''::text NOT NULL,
    phone text DEFAULT ''::text NOT NULL,
    website text DEFAULT ''::text NOT NULL,
    source text NOT NULL,
    campaign text DEFAULT ''::text NOT NULL,
    message text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'new'::text NOT NULL,
    value bigint DEFAULT 0 NOT NULL,
    score integer DEFAULT 0 NOT NULL,
    follow_up_on date,
    last_contacted_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    service text DEFAULT ''::text NOT NULL,
    CONSTRAINT leads_name_length_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 200))),
    CONSTRAINT leads_score_range_check CHECK (((score >= 0) AND (score <= 100))),
    CONSTRAINT leads_service_length_check CHECK ((char_length(service) <= 100)),
    CONSTRAINT leads_source_check CHECK ((source = ANY (ARRAY['form'::text, 'import'::text, 'referral'::text, 'event'::text, 'outbound'::text, 'other'::text]))),
    CONSTRAINT leads_status_check CHECK ((status = ANY (ARRAY['new'::text, 'contacted'::text, 'qualified'::text, 'proposal'::text, 'won'::text, 'lost'::text]))),
    CONSTRAINT leads_text_length_check CHECK (((char_length(email) <= 320) AND (char_length(company) <= 200) AND (char_length(title) <= 200) AND (char_length(phone) <= 50) AND (char_length(website) <= 500) AND (char_length(campaign) <= 200) AND (char_length(message) <= 5000))),
    CONSTRAINT leads_value_range_check CHECK (((value >= 0) AND (value <= '1000000000000'::bigint)))
);


--
-- Name: leads_id_seq; Type: SEQUENCE; Schema: app; Owner: -
--

ALTER TABLE app.leads ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME app.leads_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: users; Type: TABLE; Schema: app; Owner: -
--

CREATE TABLE app.users (
    id bigint NOT NULL,
    username text NOT NULL,
    password text NOT NULL,
    email text NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT users_email_not_empty_check CHECK ((btrim(email) <> ''::text)),
    CONSTRAINT users_username_length_check CHECK (((char_length(username) >= 1) AND (char_length(username) <= 32)))
);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: app; Owner: -
--

ALTER TABLE app.users ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME app.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version character varying NOT NULL
);


--
-- Name: forms forms_pkey; Type: CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.forms
    ADD CONSTRAINT forms_pkey PRIMARY KEY (id);


--
-- Name: forms forms_slug_key; Type: CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.forms
    ADD CONSTRAINT forms_slug_key UNIQUE (slug);


--
-- Name: lead_events lead_events_pkey; Type: CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.lead_events
    ADD CONSTRAINT lead_events_pkey PRIMARY KEY (id);


--
-- Name: leads leads_pkey; Type: CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.leads
    ADD CONSTRAINT leads_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: forms_owner_id_id_idx; Type: INDEX; Schema: app; Owner: -
--

CREATE INDEX forms_owner_id_id_idx ON app.forms USING btree (owner_id, id);


--
-- Name: lead_events_lead_id_id_idx; Type: INDEX; Schema: app; Owner: -
--

CREATE INDEX lead_events_lead_id_id_idx ON app.lead_events USING btree (lead_id, id);


--
-- Name: leads_form_id_idx; Type: INDEX; Schema: app; Owner: -
--

CREATE INDEX leads_form_id_idx ON app.leads USING btree (form_id) WHERE (form_id IS NOT NULL);


--
-- Name: leads_owner_id_follow_up_on_idx; Type: INDEX; Schema: app; Owner: -
--

CREATE INDEX leads_owner_id_follow_up_on_idx ON app.leads USING btree (owner_id, follow_up_on) WHERE (follow_up_on IS NOT NULL);


--
-- Name: leads_owner_id_id_idx; Type: INDEX; Schema: app; Owner: -
--

CREATE INDEX leads_owner_id_id_idx ON app.leads USING btree (owner_id, id);


--
-- Name: leads_owner_id_lower_email_key; Type: INDEX; Schema: app; Owner: -
--

CREATE UNIQUE INDEX leads_owner_id_lower_email_key ON app.leads USING btree (owner_id, lower(email)) WHERE (email <> ''::text);


--
-- Name: leads_owner_id_status_score_id_idx; Type: INDEX; Schema: app; Owner: -
--

CREATE INDEX leads_owner_id_status_score_id_idx ON app.leads USING btree (owner_id, status, score, id);


--
-- Name: users_lower_email_key; Type: INDEX; Schema: app; Owner: -
--

CREATE UNIQUE INDEX users_lower_email_key ON app.users USING btree (lower(email));


--
-- Name: users_lower_username_key; Type: INDEX; Schema: app; Owner: -
--

CREATE UNIQUE INDEX users_lower_username_key ON app.users USING btree (lower(username));


--
-- Name: forms update_form_timestamp; Type: TRIGGER; Schema: app; Owner: -
--

CREATE TRIGGER update_form_timestamp BEFORE UPDATE OF name, headline, intro, button_label, thanks, ask_company, ask_title, ask_phone, ask_message, active, services ON app.forms FOR EACH ROW EXECUTE FUNCTION public.moddatetime('updated_at');


--
-- Name: leads update_lead_timestamp; Type: TRIGGER; Schema: app; Owner: -
--

CREATE TRIGGER update_lead_timestamp BEFORE UPDATE ON app.leads FOR EACH ROW EXECUTE FUNCTION public.moddatetime('updated_at');


--
-- Name: users update_user_timestamp; Type: TRIGGER; Schema: app; Owner: -
--

CREATE TRIGGER update_user_timestamp BEFORE UPDATE ON app.users FOR EACH ROW EXECUTE FUNCTION public.moddatetime('updated_at');


--
-- Name: forms forms_owner_id_fkey; Type: FK CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.forms
    ADD CONSTRAINT forms_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES app.users(id) ON DELETE CASCADE;


--
-- Name: lead_events lead_events_lead_id_fkey; Type: FK CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.lead_events
    ADD CONSTRAINT lead_events_lead_id_fkey FOREIGN KEY (lead_id) REFERENCES app.leads(id) ON DELETE CASCADE;


--
-- Name: leads leads_form_id_fkey; Type: FK CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.leads
    ADD CONSTRAINT leads_form_id_fkey FOREIGN KEY (form_id) REFERENCES app.forms(id) ON DELETE SET NULL;


--
-- Name: leads leads_owner_id_fkey; Type: FK CONSTRAINT; Schema: app; Owner: -
--

ALTER TABLE ONLY app.leads
    ADD CONSTRAINT leads_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES app.users(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict dbmate


--
-- Dbmate schema migrations
--

INSERT INTO public.schema_migrations (version) VALUES
    ('20260301023749'),
    ('20260301023812'),
    ('20260301023843'),
    ('20260301023931'),
    ('20261118040000'),
    ('20261123000001'),
    ('20261123000002'),
    ('20261123000003'),
    ('20261231060000'),
    ('20261231060001'),
    ('20261231060002'),
    ('20261231070000');
