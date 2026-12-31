// Package testdb runs a temporary Postgres server for tests, so that they
// don't need, or touch, an existing one.
//
// The version is 17 if it's installed in one of the usual places, or else the one
// in the PATH. Another one can be chosen by setting GOSQL_TEST_PGBIN to
// the directory with its programs.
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

CREATE TABLE tickets (
	id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	title text NOT NULL,
	state text NOT NULL DEFAULT 'open',
	title_length integer GENERATED ALWAYS AS (length(title)) STORED
);

CREATE TABLE orders (
	id serial PRIMARY KEY,
	user_id int REFERENCES users (id),
	number text NOT NULL UNIQUE,
	tags text[] NOT NULL DEFAULT '{}',
	roles role[],
	address jsonb,
	total numeric NOT NULL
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

// binDirs are the directories in which Homebrew and Debian install version 17.
var binDirs = []string{
	"/opt/homebrew/opt/postgresql@17/bin",
	"/usr/local/opt/postgresql@17/bin",
	"/usr/lib/postgresql/17/bin",
}

// program returns the path of the server's program with the name.
func program(name string) string {
	if dir := os.Getenv("GOSQL_TEST_PGBIN"); dir != "" {
		return filepath.Join(dir, name)
	}
	for _, dir := range binDirs {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return name
}

// Start starts the server and creates its content. The
// returned stop function stops the server and deletes its files.
func Start() (conn *pgx.Conn, stop func(), err error) {
	dir, err := os.MkdirTemp("", "gosql")
	if err != nil {
		return nil, nil, err
	}
	data := filepath.Join(dir, "data")
	stop = func() {
		exec.Command(program("pg_ctl"), "-D", data, "-m", "immediate", "stop").Run()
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
		exec.Command(program("initdb"), "-D", data, "-U", "test", "-A", "trust", "-E", "UTF8"),
		exec.Command(program("pg_ctl"), "-D", data, "-o", opts, "-l", log, "-w", "start"),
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
