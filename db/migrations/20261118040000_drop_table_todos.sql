-- migrate:up
DROP TABLE app.todos;


-- migrate:down
CREATE TABLE app.todos (
  id int GENERATED ALWAYS AS IDENTITY,
  name text NOT NULL,
  done boolean NOT NULL,
  created_at timestamptz NOT NULL DEFAULT current_timestamp,
  updated_at timestamptz NOT NULL DEFAULT current_timestamp,
  PRIMARY KEY (id)
);

CREATE TRIGGER update_todos_timestamp
	BEFORE UPDATE ON app.todos
	FOR EACH ROW
	EXECUTE FUNCTION moddatetime('updated_at');
