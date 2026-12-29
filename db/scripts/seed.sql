do language plpgsql $do$
declare
begin
  INSERT INTO app.todos (name, done) VALUES ('learn ai', false);
end
$do$;
