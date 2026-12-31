-- Development seed data. Idempotent: it does nothing once the user has leads.
--
-- Creates one user you can log in as:
--   email:    dev@example.com
--   password: dev-password-123
-- (the hash below is bcrypt cost 10 of that password; development only), three
-- capture forms and 48 made-up leads. Scores follow domain.ScoreLead.
do language plpgsql $do$
declare
  dev_id bigint;
  demo_form bigint;
begin
  insert into app.users (username, email, password)
  values ('dev', 'dev@example.com', '$2a$10$okSE9aV3sc2dgej2RJxfUuCHROFUDYv0UpH255.KKE/TiBSTnOhfK')
  on conflict do nothing;
  select id into dev_id from app.users where lower(email) = 'dev@example.com';
  if exists (select 1 from app.leads where owner_id = dev_id) then
    return;
  end if;

  insert into app.forms (owner_id, slug, name, headline, intro, button_label, thanks, ask_title, ask_phone, views, submissions)
  values (dev_id, 'DEMOFORMDEMOFORMDEMOFORM22', 'Book a demo', 'See it with your own numbers',
    'Tell us a little about your team and we will set up a 20-minute walkthrough.', 'Request a demo',
    'Thanks. We will write back within one working day.', true, true, 412, 31)
  returning id into demo_form;
  insert into app.forms (owner_id, slug, name, headline, button_label, thanks, ask_message, views, submissions)
  values (dev_id, 'GUIDEFORMGUIDEFORMGUIDE222', 'Buying guide', 'Get the 2026 buying guide', 'Send me the guide',
    'Check your inbox.', false, 958, 87);
  insert into app.forms (owner_id, slug, name, headline, intro, button_label, thanks, ask_phone, services, views, submissions)
  values (dev_id, 'REQUESTFORMREQUESTFORM2222', 'Service requests', 'Tell us what you need',
    'Pick a service and leave your details. We reply within one working day.', 'Send request',
    'Your request is in. We will write back within one working day.', true,
    array['AI agents and automation', 'AI chatbot', 'AI training for teams', 'Vibe coding: idea to app', 'Vibe-coded app rescue', 'Cybersecurity check', 'Website design', 'Something else'], 140, 0);

  insert into app.leads (owner_id, form_id, name, email, company, title, phone, website, source, campaign, message, status, value, follow_up_on, last_contacted_at, created_at)
  select
    dev_id,
    case when i % 3 = 0 then demo_form end,
    first || ' ' || last,
    lower(first) || '.' || lower(last) || '@' || case when i % 5 = 0 then 'gmail.com' else slug || '.example' end,
    case when i % 11 = 0 then '' else company end,
    (array['Head of Operations', 'Marketing Manager', 'Founder', 'Buyer', '', 'IT Director', 'Office Manager'])[1 + i % 7],
    case when i % 2 = 0 then '+65 5550 ' || lpad((100 + i)::text, 4, '0') else '' end,
    case when i % 4 = 0 then 'https://' || slug || '.example' else '' end,
    (array['form', 'import', 'referral', 'form', 'event', 'outbound'])[1 + case when i % 3 = 0 then 0 else i % 6 end],
    case when i % 3 = 0 then 'spring-webinar' else '' end,
    case when i % 3 = 0 then 'We are comparing options and want to decide this quarter.' else '' end,
    status,
    case when i % 6 = 5 then 0 else (2 + i * 7 % 23) * 1000 end,
    case when status in ('contacted', 'qualified', 'proposal') and i % 4 <> 3 then current_date + (i % 9 - 3) end,
    case when status <> 'new' then now() - make_interval(days => i % 8, hours => i % 5) end,
    now() - make_interval(days => (i * i) % 29, hours => i % 13)
  from (
    select
      i,
      (array['Ada', 'Tomas', 'Mei', 'Ravi', 'Lucia', 'Noor', 'Jonas', 'Aiko'])[1 + i % 8] as first,
      (array['Park', 'Lind', 'Okafor', 'Silva', 'Tan', 'Weber', 'Haddad'])[1 + i % 7] as last,
      (array['Northwind', 'Brightwater', 'Kestrel Labs', 'Fernhill', 'Oakline', 'Tidemark', 'Copperfield', 'Larkspur', 'Stonebridge'])[1 + i % 9] as company,
      (array['northwind', 'brightwater', 'kestrel', 'fernhill', 'oakline', 'tidemark', 'copperfield', 'larkspur', 'stonebridge'])[1 + i % 9] as slug,
      case when i <= 17 then 'new' when i <= 28 then 'contacted' when i <= 36 then 'qualified' when i <= 41 then 'proposal' when i <= 45 then 'won' else 'lost' end as status
    from generate_series(1, 48) as i
  ) as people;

  -- domain.ScoreLead
  update app.leads set score =
      case when email not like '%@gmail.com' then 25 else 0 end
    + case when title ~* '\m(head|founder|director)\M' then 20 else 0 end
    + case when company <> '' then 15 else 0 end
    + case when source in ('form', 'referral') then 15 else 0 end
    + case when phone <> '' then 10 else 0 end
    + case when char_length(message) >= 20 then 10 else 0 end
    + case when website <> '' then 5 else 0 end
  where owner_id = dev_id;

  insert into app.lead_events (lead_id, kind, body, created_at)
  select id, case when form_id is null then 'created' else 'submitted' end,
    case when form_id is null then 'Imported from a file' else 'Sent “Book a demo”' || E'\n' || message end, created_at
  from app.leads where owner_id = dev_id order by id;
  insert into app.lead_events (lead_id, kind, body, created_at)
  select id, 'call', 'Talked through their current setup. Wants pricing for two sites.', last_contacted_at
  from app.leads where owner_id = dev_id and last_contacted_at is not null order by id;
end
$do$;
