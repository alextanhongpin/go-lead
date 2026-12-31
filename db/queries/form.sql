-- name: CreateForm :one
INSERT INTO app.forms (owner_id, slug, name, headline, intro, button_label, thanks, ask_company, ask_title, ask_phone, ask_message, active, services)
VALUES (@owner_id, @slug, @name, @headline, @intro, @button_label, @thanks, @ask_company, @ask_title, @ask_phone, @ask_message, @active, @services::text[])
RETURNING *;

-- name: ListForms :many
SELECT * FROM app.forms
WHERE owner_id = @owner_id AND id > @after_id
ORDER BY id
LIMIT @page_size;

-- name: UpdateForm :one
UPDATE app.forms
SET name = @name, headline = @headline, intro = @intro, button_label = @button_label, thanks = @thanks,
    ask_company = @ask_company, ask_title = @ask_title, ask_phone = @ask_phone, ask_message = @ask_message, active = @active,
    services = @services::text[]
WHERE id = @id AND owner_id = @owner_id
RETURNING *;

-- name: DeleteForm :execrows
DELETE FROM app.forms WHERE id = @id AND owner_id = @owner_id;

-- name: ViewActiveForm :one
-- Public: counts a view. Only active forms are visible.
UPDATE app.forms SET views = views + 1
WHERE slug = @slug AND active
RETURNING *;

-- name: SubmitActiveForm :one
-- Public: counts a submission. Only active forms accept one.
UPDATE app.forms SET submissions = submissions + 1
WHERE slug = @slug AND active
RETURNING *;
