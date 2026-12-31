// Package testdb runs a temporary Postgres server for tests, so that they
// don't need, or touch, an existing one. The server's programs have to be
// in the PATH.
package testdb

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jackc/pgx/v5"
)

const schema = `
CREATE TYPE role AS ENUM ('admin', 'member');

CREATE TABLE users (
	id serial PRIMARY KEY,
	email text NOT NULL UNIQUE,
	name text,
	role role NOT NULL DEFAULT 'member',
	created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE posts (
	id serial PRIMARY KEY,
	user_id int NOT NULL REFERENCES users (id),
	title text NOT NULL,
	meta_lang text NOT NULL DEFAULT 'en',
	meta_views int NOT NULL DEFAULT 0
);

CREATE FUNCTION user_stats(_user_id int, _lang text DEFAULT 'en')
	RETURNS TABLE (num_posts bigint, num_views bigint) LANGUAGE sql STABLE AS $$
	SELECT count(*), sum(meta_views) FROM posts
	WHERE user_id = _user_id AND meta_lang = _lang
$$;

CREATE PROCEDURE move_posts(_from int, _to int, INOUT _last_id int, OUT _moved bigint)
	LANGUAGE plpgsql AS $$ BEGIN
	UPDATE posts SET user_id = _to WHERE user_id = _from AND id > _last_id;
	GET DIAGNOSTICS _moved = ROW_COUNT;
	SELECT max(id) INTO _last_id FROM posts WHERE user_id = _to;
	COMMIT;
END $$;

INSERT INTO users (email, name) VALUES ('a@b.c', 'Ann'), ('d@e.f', NULL);
INSERT INTO posts (user_id, title) VALUES (1, 'One'), (1, 'Two');
`

// Start starts the server and creates its content. The
// returned stop function stops the server and deletes its files.
func Start() (conn *pgx.Conn, stop func(), err error) {
	dir, err := os.MkdirTemp("", "gosql")
	if err != nil {
		return nil, nil, err
	}
	data := filepath.Join(dir, "data")
	stop = func() {
		exec.Command("pg_ctl", "-D", data, "-m", "immediate", "stop").Run()
		os.RemoveAll(dir)
	}
	defer func() {
		if err != nil {
			stop()
		}
	}()

	opts := fmt.Sprintf("-c listen_addresses='' -k '%s'", dir)
	log := filepath.Join(dir, "log")
	for _, cmd := range []*exec.Cmd{
		exec.Command("initdb", "-D", data, "-U", "test", "-A", "trust", "-E", "UTF8"),
		exec.Command("pg_ctl", "-D", data, "-o", opts, "-l", log, "-w", "start"),
	} {
		// NOTE: the output can't be captured, the
		// server would keep it open after pg_ctl exits.
		if err := cmd.Run(); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", cmd, err)
		}
	}

	ctx := context.Background()
	conn, err = pgx.Connect(ctx, "host="+dir+" user=test dbname=postgres")
	if err != nil {
		return nil, nil, err
	}
	if _, err := conn.Exec(ctx, schema); err != nil {
		return nil, nil, err
	}
	return conn, stop, nil
}
