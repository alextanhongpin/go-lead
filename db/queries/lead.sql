-- name: CreateLead :one
INSERT INTO app.leads (owner_id, form_id, name, email, company, title, phone, website, source, campaign, message, status, value, score, follow_up_on, service)
VALUES (@owner_id, sqlc.narg(form_id), @name, @email, @company, @title, @phone, @website, @source, @campaign, @message, @status, @value, @score, sqlc.narg(follow_up_on), @service)
RETURNING *;

-- name: ImportLeads :many
-- One round trip for a whole batch. A row whose email the owner already has, or
-- that repeats an email within the batch, is skipped.
INSERT INTO app.leads (owner_id, name, email, company, title, phone, website, source, campaign, message, status, value, score, service)
SELECT @owner_id::bigint, r.name, r.email, r.company, r.title, r.phone, r.website, r.source, r.campaign, r.message, 'new', r.value, r.score, r.service
FROM (
    SELECT
        unnest(@names::text[]) AS name,
        unnest(@emails::text[]) AS email,
        unnest(@companies::text[]) AS company,
        unnest(@titles::text[]) AS title,
        unnest(@phones::text[]) AS phone,
        unnest(@websites::text[]) AS website,
        unnest(@sources::text[]) AS source,
        unnest(@campaigns::text[]) AS campaign,
        unnest(@messages::text[]) AS message,
        unnest(@lead_values::bigint[]) AS value,
        unnest(@scores::int[]) AS score,
        unnest(@services::text[]) AS service
) AS r
ON CONFLICT (owner_id, lower(email)) WHERE email <> '' DO NOTHING
RETURNING id;

-- name: GetLead :one
SELECT * FROM app.leads WHERE id = @id AND owner_id = @owner_id;

-- name: LockLead :one
SELECT * FROM app.leads WHERE id = @id AND owner_id = @owner_id FOR UPDATE;

-- name: LockLeadByEmail :one
SELECT * FROM app.leads
WHERE owner_id = @owner_id AND email <> '' AND lower(email) = lower(@email::text)
FOR UPDATE;

-- name: ListLeads :many
-- Keyset pagination, descending on (sort key, id). The sort key must match
-- domain.LeadSort.Key.
SELECT * FROM app.leads
WHERE owner_id = @owner_id
    AND (@status::text = '' OR status = @status::text)
    AND (@source::text = '' OR source = @source::text)
    AND (@form_id::bigint = 0 OR form_id = @form_id::bigint)
    AND (sqlc.narg(due_by)::date IS NULL OR (follow_up_on <= sqlc.narg(due_by)::date AND status NOT IN ('won', 'lost')))
    AND (@pattern::text = '' OR name ILIKE @pattern::text OR email ILIKE @pattern::text OR company ILIKE @pattern::text OR service ILIKE @pattern::text)
    AND (
        CASE @sort::text WHEN 'score' THEN score WHEN 'due' THEN COALESCE(DATE '2100-01-01' - follow_up_on, 0) ELSE 0 END,
        id
    ) < (@after_key::int, @after_id::bigint)
ORDER BY
    CASE @sort::text WHEN 'score' THEN score WHEN 'due' THEN COALESCE(DATE '2100-01-01' - follow_up_on, 0) ELSE 0 END DESC,
    id DESC
LIMIT @page_size;

-- name: UpdateLead :one
UPDATE app.leads
SET name = @name, email = @email, company = @company, title = @title, phone = @phone, website = @website,
    source = @source, campaign = @campaign, message = @message, status = @status, value = @value, score = @score,
    follow_up_on = sqlc.narg(follow_up_on), last_contacted_at = sqlc.narg(last_contacted_at), service = @service
WHERE id = @id AND owner_id = @owner_id
RETURNING *;

-- name: DeleteLead :execrows
DELETE FROM app.leads WHERE id = @id AND owner_id = @owner_id;

-- name: CreateLeadEvent :one
INSERT INTO app.lead_events (lead_id, kind, body)
SELECT l.id, @kind, @body FROM app.leads l WHERE l.id = @lead_id AND l.owner_id = @owner_id
RETURNING *;

-- name: CreateLeadEvents :exec
-- The same event for many leads, after an import.
INSERT INTO app.lead_events (lead_id, kind, body)
SELECT l.id, @kind, @body FROM app.leads l WHERE l.id = ANY(@lead_ids::bigint[]) AND l.owner_id = @owner_id;

-- name: ListLeadEvents :many
-- Newest first.
SELECT e.* FROM app.lead_events e
JOIN app.leads l ON l.id = e.lead_id
WHERE e.lead_id = @lead_id AND l.owner_id = @owner_id AND e.id < @before_id
ORDER BY e.id DESC
LIMIT @page_size;

-- name: LeadStatusStats :many
SELECT status, count(*) AS leads, COALESCE(sum(value), 0)::bigint AS value
FROM app.leads WHERE owner_id = @owner_id
GROUP BY status;

-- name: LeadSourceStats :many
SELECT source, count(*) AS leads, count(*) FILTER (WHERE status = 'won') AS won
FROM app.leads WHERE owner_id = @owner_id
GROUP BY source
ORDER BY leads DESC, source;

-- name: LeadDailyStats :many
SELECT (created_at AT TIME ZONE @tz::text)::date AS day, count(*) AS leads
FROM app.leads
WHERE owner_id = @owner_id AND created_at >= @since
GROUP BY day
ORDER BY day;

-- name: LeadQueueStats :one
SELECT
    count(*) FILTER (WHERE follow_up_on <= @today::date AND status NOT IN ('won', 'lost')) AS due,
    count(*) FILTER (WHERE follow_up_on < @today::date AND status NOT IN ('won', 'lost')) AS overdue
FROM app.leads WHERE owner_id = @owner_id;
