# gosql v2 features

DRAFT. Each feature is a Go input and the SQL expected from it. The examples
are meant to become the generator's test fixtures. The SQL's formatting isn't
final.

The goal is to support everything that Postgres' `SELECT`, `INSERT`, `UPDATE`,
`DELETE`, `MERGE`, `VALUES` and `CALL` can do. [Coverage](#coverage) goes
through their grammar, as of Postgres 19, and says how each part is written.

- [Conventions](#conventions), and [all of the rules](RULES.md) in short
- [Select](#select), [functions and procedures](#functions-and-procedures),
  [insert](#insert), [update](#update), [delete](#delete), [merge](#merge),
  [raw queries](#raw-queries)
- [Filter](#filter)
- [Generated code](#generated-code)
- [Coverage](#coverage)
- [Later](#later)
- [Never](#never)
- [Changes from v1](#changes-from-v1)
- [Open questions](#open-questions)

The examples use these tables and types:

```sql
CREATE TABLE users (
	id serial PRIMARY KEY,
	email text NOT NULL UNIQUE,
	name text,
	password bytea NOT NULL DEFAULT '',
	tags text[] NOT NULL DEFAULT '{}',
	search tsvector,
	created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE posts (
	id serial PRIMARY KEY,
	user_id int NOT NULL REFERENCES users (id),
	title text NOT NULL,
	is_spam bool NOT NULL DEFAULT false,
	views int NOT NULL DEFAULT 0
);

CREATE FUNCTION user_posts(user_id int) RETURNS TABLE (id int, title text)
LANGUAGE sql STABLE AS $$
	SELECT p.id, p.title FROM posts p WHERE p.user_id = $1
$$;

CREATE PROCEDURE move_posts(from_id int, to_id int, OUT moved bigint)
LANGUAGE sql AS $$
	WITH x AS (UPDATE posts SET user_id = $2 WHERE user_id = $1 RETURNING 1)
	SELECT count(*) FROM x
$$;
```

```go
type User struct {
	Id        int       `json:"id" sql:"id;-w"`
	Email     string    `json:"email" sql:"email"`
	Name      string    `json:"name" sql:"name;nullempty,coalesce"`
	CreatedAt time.Time `json:"createdAt" sql:"created_at;-w"`
}

type Post struct {
	Id     int    `sql:"id;-w"`
	UserId int    `sql:"user_id"`
	Title  string `sql:"title"`
}
```

## Conventions

**C1. Query types.** The type's name starts with `Select`, `Insert`, `Update`,
`Delete`, `Merge` or `Call`. The `rel` tag is the query's main table or, in a
select or a call, a function, e.g. `user_posts() p`.

**C2. Tags are SQL.** Every `sql` and `rel` tag is a piece of SQL.

- `$` is the value of the tagged field. Every `$` of a tag is the same value.
- If the tagged field is a struct, each `$` is the value of its next field.
- A condition without `$` has the value added at its end: `u.id =` is
  `u.id = $`, and a condition that is only a column, also with a cast, is compared
  with `=`.

**C3. Clauses.** Apart from the records that are written, and from `Limit` and
`Offset`, the values of a query are always in the struct of the clause that
uses them, e.g. `Where` or `Args`, never directly in the query.

A clause without values is a directive, i.e. `_ gosql.Xxx`, whose tag is the
text that follows the clause's keyword. The tool puts the clauses in the right
order; it doesn't need to understand their text.

The clauses with a list of items, i.e. `Where`, `Having`, `Set` and `Args`, are
always structs, with `gosql.Column` for an item without a value.

Tags are short: a name, a column, or a single expression or condition. A query
inside of another one is a nested query struct, not text (S6, S13, S14, S15).

**C4. Record fields.** The `sql` tag is a column, or an expression, which is
never written. It can be renamed with `AS`. Options can follow after a `;`,
separated by commas, e.g. `sql:"name;nullempty,coalesce"`. A `,` in place of
the `;`, as in v1, is an error.

| Option | Meaning |
|---|---|
| `-r`, `-w`, `-s`, `-i`, `-u`, `-f` | not for read, write, select, insert, update, filter |
| `nullempty` | write the zero value as `NULL` |
| `coalesce`, `coalesce(x)` | read `NULL` as the zero value, or as `x` |
| `default` | write `DEFAULT` |
| `count`, `sum`, `avg`, … | the aggregate of the column (S10), `distinct` can be added |
| `json`, `xml` | encode and decode the value |

**C5. Checking.** The generated SQL is prepared and planned, but not executed,
by a live database. Planning is needed for what preparing misses, e.g. a target
of `ON CONFLICT` without a unique index. `CALL` can only be prepared. An error
is reported at the Go field that the faulty text came from.

**C6. Postgres version.** 14 or later. What needs a later one, e.g. `MERGE`,
works if the database supports it.

## Select

**S1. One row.** `LIMIT 1` is added if the query has no limit of its own, and if it
doesn't always have one row, like aggregates without `GROUP BY`.

```go
type SelectUserQuery struct {
	User  *User `rel:"users u"`
	Where struct {
		Id int `sql:"u.id"`
	}
}
```
```sql
SELECT u.id, u.email, COALESCE(u.name, ''), u.created_at
FROM users u
WHERE u.id = $1
LIMIT 1
```

**S2. Many rows.** The same SQL for a slice, and for an iterator, i.e. a
`func(*User) error` or an interface with one such method. A slice is replaced,
not appended to. An error returned by an iterator stops the query.

```go
type SelectUsersQuery struct {
	Users []*User `rel:"users u"`
}
```
```sql
SELECT u.id, u.email, COALESCE(u.name, ''), u.created_at
FROM users u
```

**One column.** No struct is needed. If the field's type isn't a record, then
the last part of the `rel` tag is the column, also with a schema or an alias,
e.g. `public.users.id` or `users.id u`. A slice is many rows, except `[]byte`.

```go
type SelectUserIdQuery struct {
	Id    int `rel:"users.id"`
	Where struct {
		Email string `sql:"email"`
	}
}

type SelectUserIdsQuery struct {
	Ids []int `rel:"users.id"`
}
```
```sql
SELECT users.id FROM users WHERE email = $1 LIMIT 1
```
```sql
SELECT users.id FROM users
```

**S3. Conditions**

```go
Where struct {
	CreatedAfter time.Time     `sql:"u.created_at >"`
	MaxAge       time.Duration `sql:"u.created_at > now() - $::interval"`
	Email        string        `sql:"lower(u.email) = lower($)"`
	Ids          []int         `sql:"u.id = ANY($)"`
	_            gosql.Column  `sql:"u.name IS NOT NULL"`
}
```
```sql
SELECT u.id FROM users u
WHERE u.created_at > $1
AND u.created_at > now() - $2::interval
AND lower(u.email) = lower($3)
AND u.id = ANY($4)
AND u.name IS NOT NULL
```

**S4. AND, OR and nesting.** Conditions are joined with `AND`, unless the
`bool` tag says `or`. A nested struct is a group in parentheses. A group named
`Or` is joined with `OR`, and one named `And` with `AND`, without a tag. More
groups can be numbered, e.g. `Or2`.

```go
Where struct {
	Email string `sql:"u.email"`
	And   struct {
		Name string `sql:"u.name"`
		Tag  string `sql:"$ = ANY(u.tags)" bool:"or"`
	}
	Or struct {
		Id   int          `sql:"u.id"`
		_    gosql.Column `sql:"u.name IS NULL"`
	}
}
```
```sql
SELECT u.id FROM users u
WHERE u.email = $1
AND (
	u.name = $2
	OR $3 = ANY(u.tags)
)
OR (
	u.id = $4
	AND u.name IS NULL
)
```

**S5. Conditions with more values.** A struct with a tag, e.g. for `BETWEEN`.

```go
Where struct {
	CreatedAt struct {
		From time.Time
		To   time.Time
	} `sql:"u.created_at BETWEEN $ AND $"`
}
```
```sql
SELECT u.id FROM users u WHERE u.created_at BETWEEN $1 AND $2
```

**S6. Joins.** `InnerJoin`, `LeftJoin`, `RightJoin`, `FullJoin`, `CrossJoin`.

```go
type SelectSpammersQuery struct {
	Users []*User `rel:"users u"`
	Join  struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
	}
	Where struct {
		_ gosql.Column `sql:"p.is_spam"`
	}
}
```
```sql
SELECT u.id, u.email, COALESCE(u.name, ''), u.created_at
FROM users u
LEFT JOIN posts p ON p.user_id = u.id
WHERE p.is_spam
```

A column of a relation whose rows can be missing because of an outer join needs
a type that can be `NULL`, or `coalesce`, even if it's `NOT NULL` in the table.

A join with a longer condition, or with values, is a struct. It starts with the
directive, and `On` has the conditions, with the same rules as in `Where`.

A query struct is joined with a `join` tag, which has the kind of the join (`inner`,
`left`, `right`, `full`, or `cross`) and the name of the query, optionally with
`lateral`. If the join has conditions, then the query is in a struct with `On`.

```go
// PostStats can be joined in any query.
type PostStats struct {
	_ []struct {
		PostId  int `sql:"r.post_id"`
		Reports int `sql:"count(*) AS reports"`
	} `rel:"reports r"`
	_ gosql.GroupBy `sql:"r.post_id"`
}

type SelectReportedPostsQuery struct {
	Posts []*ReportedPost `rel:"posts p"`
	Join  struct {
		Author struct {
			_  gosql.LeftJoin `sql:"users u"`
			On struct {
				_     gosql.Column `sql:"u.id = p.user_id"`
				Since time.Time    `sql:"u.created_at >="`
			}
		}
		Stats struct {
			Query PostStats `join:"inner s"`
			On    struct {
				_          gosql.Column `sql:"s.post_id = p.id"`
				MinReports int          `sql:"s.reports >="`
			}
		}
		Next struct {
			_     gosql.Relation `rel:"posts n"`
			Where struct {
				_ gosql.Column `sql:"n.user_id = p.user_id"`
				_ gosql.Column `sql:"n.id > p.id"`
			}
			_ gosql.OrderBy `sql:"n.id"`
			_ gosql.Limit   `sql:"1"`
		} `join:"left n;lateral"`
	}
}
```
```sql
SELECT p.id, u.email, n.title
FROM posts p
LEFT JOIN users u ON u.id = p.user_id
	AND u.created_at >= $1
INNER JOIN (
	SELECT r.post_id, count(*) AS reports
	FROM reports r
	GROUP BY r.post_id
) s ON s.post_id = p.id
	AND s.reports >= $2
LEFT JOIN LATERAL (
	SELECT n.*
	FROM posts n
	WHERE n.user_id = p.user_id
	AND n.id > p.id
	ORDER BY n.id
	LIMIT 1
) n ON true
```

A lateral join without conditions gets `ON true`. All others, except for
`CrossJoin`, need at least one.

**S7. Columns of joined tables, nested records.** `*` stands for the columns of
the struct: `u.*` for those of the relation `u`, `address_*` for those with a
prefix, and just `*` for an embedded struct. If the struct is a pointer, and an
outer join didn't find a row for it, then it's `nil`. For that it needs a field
with a `NOT NULL` column, e.g. the primary key.

```go
type PostWithUser struct {
	Post `sql:"p.*"`
	User User `sql:"u.*"`
}

type SelectPostsQuery struct {
	Posts []*PostWithUser `rel:"posts p"`
	Join  struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
}
```
```sql
SELECT p.id, p.user_id, p.title,
	u.id, u.email, COALESCE(u.name, ''), u.created_at
FROM posts p
JOIN users u ON u.id = p.user_id
```

**S8. ORDER BY, LIMIT, OFFSET.** The limit and the offset are either a
directive with a constant, or a field. The tag of a field is its default, used
if the value is zero. A zero value without a default is no limit. A pointer is
passed as it is, i.e. `nil` is no limit, and zero is zero.

```go
type SelectLatestUsersQuery struct {
	Users  []*User `rel:"users u"`
	_      gosql.OrderBy `sql:"u.name DESC NULLS LAST, u.id"`
	Limit  int `sql:"20"`
	Offset int
}
```
```sql
SELECT u.id, u.email, COALESCE(u.name, ''), u.created_at
FROM users u
ORDER BY u.name DESC NULLS LAST, u.id
LIMIT $1 OFFSET $2
```

**S9. Count, Exists, NotExists.** Selected by the field's name. To select a
column called e.g. `count`, the field needs another name. `ORDER BY`, `LIMIT`
and `OFFSET` can't be used with them.

```go
type SelectUserCountQuery struct {
	Count int `rel:"users u"`
}
```
```sql
SELECT COUNT(*) FROM users u
```

```go
type SelectUserExistsQuery struct {
	Exists bool `rel:"users u"`
	Where  struct {
		Email string `sql:"u.email"`
	}
}
```
```sql
SELECT EXISTS (SELECT 1 FROM users u WHERE u.email = $1)
```

**S10. Aggregates.** `GroupBy`, `Having`, and options for the common aggregates. The
`where` tag is the `FILTER`. Other aggregates, e.g. `string_agg`, are expressions.

```go
type SelectPostCountsQuery struct {
	Counts []struct {
		Email string `sql:"u.email"`
		Posts int    `sql:"p.id;count"`
		Spam  int    `sql:"p.id;count" where:"p.is_spam"`
	} `rel:"users u"`
	Join struct {
		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
	}
	_      gosql.GroupBy `sql:"u.id"`
	Having struct {
		MinPosts int `sql:"count(p.id) >="`
	}
}
```
```sql
SELECT u.email, COUNT(p.id), COUNT(p.id) FILTER (WHERE p.is_spam)
FROM users u
LEFT JOIN posts p ON p.user_id = u.id
GROUP BY u.id
HAVING count(p.id) >= $1
```

**S11. Window functions.** Each window is a field of `Window`, the tag is its
name. The frame, if needed, is e.g. `gosql.Frame` with `ROWS 6 PRECEDING`. A window can
build on a preceding one with `_ gosql.Window`, whose tag is the other one's name.

```go
type SelectRankedPostsQuery struct {
	Posts []struct {
		Id   int `sql:"p.id"`
		Rank int `sql:"rank() OVER w"`
	} `rel:"posts p"`
	Window struct {
		W struct {
			_ gosql.PartitionBy `sql:"p.user_id"`
			_ gosql.OrderBy     `sql:"p.views DESC"`
		} `sql:"w"`
	}
}
```
```sql
SELECT p.id, rank() OVER w
FROM posts p
WINDOW w AS (PARTITION BY p.user_id ORDER BY p.views DESC)
```

**S12. DISTINCT and locking.** `Distinct` and `DistinctOn`, and `ForUpdate`,
`ForNoKeyUpdate`, `ForShare` and `ForKeyShare` with the options `nowait` and
`skip locked`.

```go
type SelectTopPostsQuery struct {
	Posts []*Post `rel:"posts p"`
	_     gosql.DistinctOn `sql:"p.user_id"`
	_     gosql.OrderBy  `sql:"p.user_id, p.views DESC"`
}

type SelectNextPostQuery struct {
	Post  *Post `rel:"posts p"`
	_     gosql.ForUpdate `sql:"p;skip locked"`
}
```
```sql
SELECT DISTINCT ON (p.user_id) p.id, p.user_id, p.title
FROM posts p
ORDER BY p.user_id, p.views DESC
```
```sql
SELECT p.id, p.user_id, p.title
FROM posts p
LIMIT 1
FOR UPDATE OF p SKIP LOCKED
```

**S13. WITH.** Works in every kind of query except `CALL`. Each field of `With`
is itself a query struct, either declared elsewhere and reused, or unnamed. Its
tag is the name by which the other queries select from it, with the options
`materialized` and `not materialized`.

```go
type SelectTopAuthorsQuery struct {
	With struct {
		Active SelectActiveUsersQuery `sql:"active"`
		Stats  struct {
			_ []struct {
				UserId int `sql:"p.user_id"`
				Posts  int `sql:"count(*) AS posts"`
			} `rel:"posts p"`
			Where struct {
				MinViews int `sql:"p.views >="`
			}
			_ gosql.GroupBy `sql:"p.user_id"`
		} `sql:"stats;materialized"`
	}
	Authors []*Author `rel:"active a"`
	Join    struct {
		_ gosql.InnerJoin `sql:"stats s ON s.user_id = a.id"`
	}
}
```
```sql
WITH active AS (
	SELECT u.id, u.email
	FROM users u
	WHERE u.created_at > $1
), stats AS MATERIALIZED (
	SELECT p.user_id, count(*) AS posts
	FROM posts p
	WHERE p.views >= $2
	GROUP BY p.user_id
)
SELECT a.id, a.email, s.posts
FROM active a
INNER JOIN stats s ON s.user_id = a.id
```

- The "rel" field only describes the columns, it's never filled, so it's named `_`.
- With a `gosql.Relation` in its place all of the columns are selected, `p.*`. The same
  works for queries that are joined, and in `From` and `Using`.
- An expression needs a name: `count(*) AS posts`.
- `RECURSIVE` is added if a set operation of the query (S14) selects from the
  query itself.
- Each query is checked on its own, and whether its columns can be `NULL` is
  known to the queries that select from it.
- A query that selects from another one in `With` can't be executed alone. If
  it's declared separately, it needs `gosql:ignore`.
- The queries can also write, see W1.

**S14. UNION, INTERSECT, EXCEPT.** The fields `Union`, `UnionAll`, `Intersect`,
`IntersectAll`, `Except` and `ExceptAll` are query structs too. If there are more
of the same, they're numbered, e.g. `Union2`. They're executed in the order of the
fields, so `Intersect`, which Postgres executes first, can't follow the others.
The outer `OrderBy`, `Limit` and `Offset` belong to the combined result.

```go
type SelectNamesQuery struct {
	Names    []string `rel:"users.email u"`
	UnionAll struct {
		_     []string `rel:"posts.title p"`
		Where struct {
			UserId int `sql:"p.user_id"`
		}
	}
}
```
```sql
SELECT u.email
FROM users u
UNION ALL
SELECT p.title
FROM posts p
WHERE p.user_id = $1
```

**S15. Subqueries in conditions.** They're query structs too, and can be used in
`Where`, `Having` and in the conditions of joins. `Exists` and `NotExists`,
numbered if there are more of them, are recognized by their name. Others need a
tag with an operator, and take the place of its value. In `Exists` the columns
don't matter, so `gosql.Relation` is enough.

```go
type SelectWritersQuery struct {
	Users []*User `rel:"users u"`
	Where struct {
		NotExists struct {
			_     gosql.Relation `rel:"posts p"`
			Where struct {
				_      gosql.Column `sql:"p.user_id = u.id"`
				Titles []string     `sql:"p.title = ANY"`
			}
		}
		Popular struct {
			_     []int `rel:"posts.user_id p"`
			Where struct {
				MinViews int `sql:"p.views >="`
			}
		} `sql:"u.id IN"`
	}
}
```
```sql
SELECT u.id, u.email
FROM users u
WHERE NOT EXISTS (
	SELECT 1
	FROM posts p
	WHERE p.user_id = u.id
	AND p.title = ANY($1)
)
AND u.id IN (
	SELECT p.user_id
	FROM posts p
	WHERE p.views >= $2
)
```

A selected column can't be a subquery, a lateral join does the same. Neither can
the main `rel`, for that there's `With`.

## Functions and procedures

A name followed by `()` is a function, or a procedure. Its arguments are in
`Args`. If there are none, then `Args` isn't needed.

**P1. Functions as tables.** The rest of select, e.g. joins, `Where` and filters,
works with them too. They can be used also in nested queries.

```go
type SelectUserPostsQuery struct {
	Posts []struct {
		Id    int    `sql:"id"`
		Title string `sql:"title"`
	} `rel:"user_posts() p"`
	Args struct {
		UserId int `sql:"user_id"`
	}
	_ gosql.OrderBy `sql:"p.title"`
}
```
```sql
SELECT p.id, p.title
FROM user_posts(user_id => $1) p
ORDER BY p.title
```

The tag of an argument is the name of the parameter, so the order of the fields
doesn't matter. The full form, e.g. `sql:"user_id => $::int4"`, is for casts and
other expressions. The name can be left out if there's only one argument, or if the
parameters have no names, as in many built-in functions. The arguments are then
passed in the order of the fields.

`VARIADIC` is added by the tool. A function that returns `record` needs its columns
after the alias, e.g. `jsonb_to_recordset() AS x (id int, title text)`, and
`WITH ORDINALITY` is written there too.

**P2. Joined functions.** The arguments can use the tables that precede the join.
If there are no conditions then it's `ON true`.

```go
type SelectUsersWithPostsQuery struct {
	Users []struct {
		Id    int     `sql:"id"`
		Title *string `sql:"p.title"`
	} `rel:"users u"`
	Join struct {
		Posts struct {
			_    gosql.LeftJoin `sql:"user_posts() p"`
			Args struct {
				_ gosql.Column `sql:"user_id => u.id"`
			}
			On struct {
				Title string `sql:"p.title LIKE"`
			}
		}
	}
}
```
```sql
SELECT u.id, p.title
FROM users u
LEFT JOIN user_posts(user_id => u.id) p ON p.title LIKE $1
```

The first item of `From`, or `Using`, can be a function in the same way.

**P3. Calls.** `Call` is for a function, or a procedure, on its own. The tool finds
out which of them it is. The result can be a struct, a slice, an iterator, a single
value, or a `gosql.Relation` if it's not needed.

```go
type CallUpperQuery struct {
	Result string `rel:"upper()"`
	Args   struct {
		Text string
	}
}

type CallNotifyQuery struct {
	_    gosql.Relation `rel:"pg_notify()"`
	Args struct {
		_       gosql.Column `sql:"'users'"`
		Payload string
	}
}
```
```sql
SELECT * FROM upper($1)
```
```sql
SELECT FROM pg_notify('users', $1)
```

**P4. Procedures.** The output parameters are read into the result by their
names. Postgres requires them in the call, as `NULL`; the tool adds them.

```go
type CallMovePostsQuery struct {
	Result struct {
		Moved int64 `sql:"moved"`
	} `rel:"move_posts()"`
	Args struct {
		FromId int `sql:"from_id"`
		ToId   int `sql:"to_id"`
	}
}
```
```sql
CALL move_posts(from_id => $1, to_id => $2, moved => NULL)
```

A procedure that commits can't be called inside of a transaction.

## Insert

**I1. One row.** Expressions, and columns of other tables, are not written. The
columns of a nested pointer that is `nil` are `NULL`.

```go
type InsertUserQuery struct {
	User *User `rel:"users u"`
}
```
```sql
INSERT INTO users AS u (email, name)
VALUES ($1, $2)
```

`nullempty` is handled in Go, i.e. `$2` is `pgxdb.NullEmpty(q.User.Name)`. In SQL
it would need a cast for most of the types.

**I2. Many rows.** One parameter for each of the values, so the SQL is put
together when the query is executed. If there are more than 65535 of them, which
is the limit of Postgres, then the method returns `gosql.ErrTooManyParams`, and it
is up to the caller to split the slice. If the slice is empty nothing is executed.

```go
type InsertUsersQuery struct {
	Users []*User `rel:"users u"`
}
```
```sql
INSERT INTO users AS u (email, name)
VALUES ($1, $2), ($3, $4)
```

With the option `unnest`, i.e. `rel:"users u;unnest"`, there's one array for each
of the columns. The SQL is then constant and the number of rows isn't limited, but
the columns can't be arrays themselves.

```sql
INSERT INTO users AS u (email, name)
SELECT * FROM unnest($1::text[], $2::text[])
```

**I3. RETURNING.** `Return` lists the columns that are read back into the
record. `*` stands for all of the record's columns, not for the table's. To read
them into something else use a field named `Result`, either a record, or a
single value whose tag is the column, e.g. `Result int` with `sql:"id"`.

```go
type InsertUserReturningQuery struct {
	User *User `rel:"users u"`
	_    gosql.Return `sql:"id, created_at"`
}
```
```sql
INSERT INTO users AS u (email, name)
VALUES ($1, $2)
RETURNING u.id, u.created_at
```

`Return` with many rows relies on Postgres returning them in the order in which
they were inserted. It does, but its documentation doesn't promise it. If some of
the rows may be skipped because of `OnConflict` then only `Result` can be used.

**I4. ON CONFLICT.** `Conflict` has the columns with the unique index, and
`ConflictWhere` the predicate, if the index is a partial one. `Constraint` can be
used instead of them. The action is either `DoNothing` or an update: `Update`
lists the columns to be overwritten, `*` stands for all of those that are written
except for the ones in `Conflict`. `Set` and `Where` are for the rest, both can
have values and subqueries.

```go
type InsertPostsUpsertQuery struct {
	Posts      []*Post `rel:"posts p"`
	OnConflict struct {
		_   gosql.Conflict `sql:"id"`
		_   gosql.Update   `sql:"title"`
		Set struct {
			_ gosql.Column `sql:"views = p.views + EXCLUDED.views"`
		}
		Where struct {
			UserId int `sql:"p.user_id"`
		}
	}
}
```
```sql
INSERT INTO posts AS p (id, user_id, title)
VALUES ($2, $3, $4), ($5, $6, $7)
ON CONFLICT (id) DO UPDATE SET
	title = EXCLUDED.title,
	views = p.views + EXCLUDED.views
WHERE p.user_id = $1
```

**I5. Listing the columns, and DEFAULT.** `gosql.Insert` lists the columns to be
written, `"*"` stands for those that are written anyway. One that's listed by name is
written with the record's value in spite of `-w`, `-i` and `default`. If it's
`GENERATED ALWAYS AS IDENTITY` then `OVERRIDING SYSTEM VALUE` is added. In an update
`gosql.Update` does the same. A column with `DEFAULT` in `Set` is left out.

```go
type InsertUsersRestoredQuery struct {
	Users []*User      `rel:"users u;unnest"`
	_     gosql.Insert `sql:"*, id"`
	Set   struct {
		_ gosql.Column `sql:"name = DEFAULT"`
	}
}
```
```sql
INSERT INTO users AS u (id, email)
SELECT * FROM unnest($1::integer[], $2::text[])
```

**I6. INSERT from a query.** `Select` is a query struct. The names of its columns
are those of the table's columns.

```go
type InsertCopiedPostsQuery struct {
	_      gosql.Relation `rel:"posts"`
	Select struct {
		_ []struct {
			UserId int    `sql:"p.user_id"`
			Title  string `sql:"upper(p.title) AS title"`
		} `rel:"posts p"`
		Where struct {
			PostId int `sql:"p.id"`
		}
	}
}
```
```sql
INSERT INTO posts (user_id, title)
SELECT p.user_id, upper(p.title) AS title
FROM posts p
WHERE p.id = $1
```

**I7. Set, From and Where.** They work as in update. `Set` is for the values that
don't come from the record, and it wins if both have the same column. The values of
many records are in `new`. `Return` can't be used for many records together with
`From` or `Where`, use `Result`.

```go
type InsertUserPostsQuery struct {
	Posts []*NewPost `rel:"posts;unnest"`
	Set   struct {
		_ gosql.Column `sql:"user_id = u.id"`
	}
	From struct {
		_ gosql.Relation `sql:"users u"`
	}
	Where struct {
		Email string `sql:"u.email"`
	}
}
```
```sql
INSERT INTO posts (title, views, user_id)
SELECT new.title, new.views, u.id
FROM unnest($1::text[], $2::integer[]) WITH ORDINALITY new (title, views, ord), users u
WHERE u.email = $3
```

## Update

**U1. By key.** A record that has the table's primary key is always matched by it,
and the key is never written. `gosql.Key` names other columns to match by, e.g.
`tenant_id, number`.

```go
type UpdateUserQuery struct {
	User *User `rel:"users u"`
}
```
```sql
UPDATE users AS u SET
	email = $1,
	name = $2
WHERE u.id = $3
```

**U2. Conditions.** `Where` is the same as in select. If the record has a key then
the conditions are added to it, e.g. to check that nobody else has changed the row
in the meantime. If there's neither a key nor `Where`, i.e. if all of the rows are
to be updated, then it needs `gosql.All`.

```go
type UpdateUserNameQuery struct {
	User struct {
		Name string `sql:"name"`
	} `rel:"users u"`
	Where struct {
		Email string `sql:"u.email"`
	}
}
```
```sql
UPDATE users AS u SET
	name = $1
WHERE u.email = $2
```

**U3. Set.** For what isn't just a value of the record. It wins if both have the
same column. Without a record the "rel" field is a `gosql.Relation`.

```go
type UpdatePostViewsQuery struct {
	_   gosql.Relation `rel:"posts p"`
	Set struct {
		Views int          `sql:"views = p.views +"`
		_     gosql.Column `sql:"title = trim(p.title)"`
	}
	Where struct {
		Id int `sql:"p.id"`
	}
}
```
```sql
UPDATE posts AS p SET
	views = p.views + $1,
	title = trim(p.title)
WHERE p.id = $2
```

A value that should be kept if there's no new one is a pointer with
`sql:"title = COALESCE($, p.title)"`.

**U4. From.** It starts with a table, or with a query whose tag is its name, and
continues with joins, as in S6. Their conditions can't use the updated table, those
that do belong in `Where`.

```go
type UpdateSpammersQuery struct {
	User struct {
		Name string `sql:"name"`
	} `rel:"users u"`
	From struct {
		_ gosql.Relation `sql:"posts p"`
	}
	Where struct {
		_ gosql.Column `sql:"p.user_id = u.id"`
		_ gosql.Column `sql:"p.is_spam"`
	}
}
```
```sql
UPDATE users AS u SET
	name = $1
FROM posts p
WHERE p.user_id = u.id
AND p.is_spam
```

**U5. Many records.** They're matched by key. The limit of 65535 parameters and the
option `unnest` are the same as in I2. The conditions, and `Set`, can use the values
of the records through `new`, e.g. `u.created_at = new.created_at`. If the slice has
the same key more than once, then only one of the records is written.

```go
type UpdateUsersQuery struct {
	Users []*User `rel:"users u"`
}
```
```sql
UPDATE users AS u SET
	email = new.email,
	name = new.name
FROM (VALUES ($1::int4, $2::text, $3::text, 1), ($4, $5, $6, 2)) new (id, email, name, ord)
WHERE u.id = new.id
```

**U6. Results.** `Return` and `Result` work as in I3. `Return` needs a key. With many
records `ord` tells which record a row belongs to, so some of them can be missing.
`RowsAffected`, if there are no results, gets the number of rows. It works also in
insert. Without any of these an update that matches nothing isn't noticed.

## Delete

The rules are the same as in update, `Using` takes the place of `From`.

**D1. By key.** The "rel" field says what to delete, it isn't the result. A record
that has the table's primary key, or just the key itself, deletes that row. Here
too `gosql.Key` names other columns.

```go
type DeletePostQuery struct {
	Id int `rel:"posts.id"`
}
```
```sql
DELETE FROM posts
WHERE posts.id = $1
```

**D2. Conditions.** They're added to the key, if there's one. Without a record the
"rel" field is a `gosql.Relation`. Without a key and `Where` it needs `gosql.All`.

```go
type DeleteSpamQuery struct {
	_     gosql.Relation `rel:"posts p"`
	Where struct {
		_        gosql.Column `sql:"p.is_spam"`
		MaxViews int          `sql:"p.views <"`
	}
}
```
```sql
DELETE FROM posts AS p
WHERE p.is_spam
AND p.views < $1
```

**D3. Using and results.** `Return`, `Result` and `RowsAffected` work as in U6.

```go
type DeleteUserPostsQuery struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		_ gosql.Relation `sql:"users u"`
	}
	Where struct {
		_     gosql.Column `sql:"u.id = p.user_id"`
		Email string       `sql:"u.email"`
	}
	Result []*Post
}
```
```sql
DELETE FROM posts AS p
USING users u
WHERE u.id = p.user_id
AND u.email = $1
RETURNING p.id, p.user_id, p.title
```

**D4. Many records.** Only the columns of the key are sent, and the conditions can
use them through `keys`. An empty slice deletes nothing. The limit of parameters
and the option `unnest` are the same as in I2.

```go
type DeletePostsQuery struct {
	Ids []int `rel:"posts.id"`
}
```
```sql
DELETE FROM posts
USING (VALUES ($1::int4, 1), ($2, 2)) keys (id, ord)
WHERE posts.id = keys.id
```

## Writes in With

**W1. Several writes in one statement.** The queries in `With` can also be inserts,
updates and deletes. The kind is given by the name of the type, or, if it has none,
by the name of the field: `Insert`, `Update` or `Delete`, either alone or followed
by a capital letter, a digit or an underscore. So `Deleted` is a select.

```go
type SelectNewUserQuery struct {
	With struct {
		InsertUser struct {
			User *User        `rel:"users"`
			_    gosql.Return `sql:"id"`
		} `sql:"new_user"`
		InsertPosts struct {
			Posts []*NewPost `rel:"posts;unnest"`
			Set   struct {
				_ gosql.Column `sql:"user_id = u.id"`
			}
			From struct {
				_ gosql.Relation `sql:"new_user u"`
			}
			_ gosql.Return `sql:"id"`
		} `sql:"new_posts"`
	}
	User struct {
		Id    int `sql:"u.id"`
		Posts int `sql:"count(p.id)"`
	} `rel:"new_user u"`
	Join struct {
		_ gosql.LeftJoin `sql:"new_posts p ON true"`
	}
	_ gosql.GroupBy `sql:"u.id"`
}
```
```sql
WITH new_user AS (
	INSERT INTO users (email, name)
	VALUES ($1, $2)
	RETURNING users.id
), new_posts AS (
	INSERT INTO posts (title, views, user_id)
	SELECT new.title, new.views, u.id
	FROM unnest($3::text[], $4::integer[]) WITH ORDINALITY new (title, views, ord), new_user u
	RETURNING posts.id
)
SELECT u.id, count(p.id)
FROM new_user u
LEFT JOIN new_posts p ON true
GROUP BY u.id
LIMIT 1
```

- Only the main query returns something to Go. In `With`, `Return` and `Result` say
  which columns the other queries can use. `Return` can list any of the table's
  columns, also those that the record doesn't have.
- `RowsAffected` is the number of the main query, it can't be used in `With`.
- All of the slices need `unnest`. An empty one doesn't skip the statement, the other
  queries are still executed.
- Only the outermost `With` can have queries that write.

What the tool can't find out:

- The queries don't see each other's changes in the tables, only what's returned by
  those in `With`. Above, selecting from `users` would not find the new user.
- A row should be written only once. If two of the queries update the same row, then
  only one of the updates happens, without an error.
- Records that are left out by a condition, or by a join, are not reported. If that
  matters then return their number, as above, and roll back.

## Merge

Needs Postgres 15, and 17 for `NotMatchedBySource`, `Return` and `Result`, and in
`With`. If it's enough to insert or update, then `OnConflict` is simpler, and safer
if there are more of them at the same time.

**M1. Merging records.** They're matched by the primary key, or by `gosql.Key`, and
their values are in `new`. The branches are `Matched`, `NotMatched` and
`NotMatchedBySource`, numbered if there are more of the same. The first one that
applies is used. A branch is a directive, or a struct if it has also `Where` or
`Set`.

```go
type MergePostsQuery struct {
	Posts   []*Post   `rel:"posts p;unnest"`
	_       gosql.Key `sql:"user_id, id"`
	Matched struct {
		_   gosql.Update `sql:"*"`
		Set struct {
			_ gosql.Column `sql:"is_spam = false"`
		}
	}
	NotMatched         gosql.Insert `sql:"*"`
	NotMatchedBySource struct {
		Where struct {
			UserId int `sql:"p.user_id"`
		}
		_ gosql.Delete
	}
	_ gosql.Return `sql:"id"`
}
```
```sql
MERGE INTO posts AS p
USING unnest($1::integer[], $2::integer[], $3::text[]) WITH ORDINALITY new (id, user_id, title, ord)
ON p.id = new.id AND p.user_id = new.user_id
WHEN MATCHED THEN UPDATE SET
	title = new.title,
	is_spam = false
WHEN NOT MATCHED THEN INSERT (user_id, title)
	VALUES (new.user_id, new.title)
WHEN NOT MATCHED BY SOURCE AND p.user_id = $4 THEN DELETE
RETURNING new.ord, p.id
```

With `NotMatchedBySource` an empty slice is executed too. In this example it deletes
all of the user's posts.

**M2. Merging other rows.** `Using` has a table, a query, or a function, and `On`
the conditions. `Set` is used for both updates and inserts.

```go
type MergeCopiedPostsQuery struct {
	_     gosql.Relation `rel:"posts p"`
	Using struct {
		Source struct {
			_ []struct {
				Title string `sql:"title"`
				Views int    `sql:"views"`
			} `rel:"posts x"`
			Where struct {
				UserId int `sql:"x.user_id"`
			}
		} `sql:"s"`
	}
	On struct {
		_      gosql.Column `sql:"p.title = s.title"`
		UserId int          `sql:"p.user_id"`
	}
	Matched struct {
		Where struct {
			_ gosql.Column `sql:"s.views = 0"`
		}
		_ gosql.Delete
	}
	Matched2 struct {
		Set struct {
			_ gosql.Column `sql:"views = s.views"`
		}
	}
	NotMatched struct {
		Set struct {
			UserId int          `sql:"user_id"`
			_      gosql.Column `sql:"title = s.title"`
		}
	}
	Result []struct {
		Action string `sql:"merge_action()"`
		Id     int    `sql:"id"`
	}
}
```
```sql
MERGE INTO posts AS p
USING (
	SELECT x.title, x.views
	FROM posts x
	WHERE x.user_id = $1
) s
ON p.title = s.title AND p.user_id = $2
WHEN MATCHED AND s.views = 0 THEN DELETE
WHEN MATCHED THEN UPDATE SET
	views = s.views
WHEN NOT MATCHED THEN INSERT (user_id, title)
	VALUES ($3, s.title)
RETURNING merge_action(), p.id
```

## Raw queries

**R1. The whole query as SQL.** For what is easier to write, or to read, as
SQL. It's in a file next to the Go code, and gets the same checks and the same
generated code. The columns are matched with the fields by name. See section 16
of [RULES.md](RULES.md).

```go
type SelectSimilarUsersQuery struct {
	Users []struct {
		Id    int    `sql:"id"`
		Email string `sql:"email"`
	} `raw:"similar_users.sql"`
	Args struct {
		UserId int `sql:"$1"`
		Max    int `sql:"$2"`
	}
}
```

`similar_users.sql`:

```sql
SELECT b.id, b.email
FROM users a
JOIN LATERAL (
	SELECT u.id, u.email FROM users u
	WHERE u.id <> a.id AND u.tags && a.tags
	LIMIT $2
) b ON true
WHERE a.id = $1
```

**R2. Short queries.** The SQL can also be in the tag.

```go
type RawAnalyzeQuery struct {
	_ gosql.Relation `raw:"ANALYZE users"`
}
```

```sql
ANALYZE users
```

**R3. Other clauses.** A raw query in `With` can be used like a table, e.g. with a
filter. Its placeholders are renumbered.

```go
type SelectSimilarUserListQuery struct {
	With struct {
		Similar struct {
			Users []UserEmail `raw:"similar_users.sql"`
			Args  struct {
				UserId int `sql:"$1"`
				Max    int `sql:"$2"`
			}
		} `sql:"similar"`
	}
	Users  []UserEmail `rel:"similar s"`
	Filter FilterSimilarUsers
	Total  int
}
```

## Filter

Lets end-users filter, sort and page through the results. The SQL is put
together at run time, from columns known when the code is generated.

**F1. Filter types.** The type's name starts with `Filter` and it embeds
`filter.Params`. The keys for end-users are the names of the record's fields in
JSON. `Extra` has columns that the record doesn't have.

```go
type FilterPosts struct {
	Post  *Post `rel:"posts p"`
	Extra struct {
		Author string `json:"author" sql:"u.email"`
	}
	_ gosql.TextSearch `sql:"u.search"`
	filter.Params
}
```

The tool generates `ParseFilter`, `ParseSort`, `TextSearch`, and a typed method
for each of the columns, e.g. `UserId(op filter.Op, v int)`.

**F2. Queries with a filter.** The end-user's part is always in parentheses, so
that an `OR` can't get around the other conditions.

```go
type SelectFilteredPostsQuery struct {
	Posts []*Post `rel:"posts p"`
	Join  struct {
		_ gosql.InnerJoin `sql:"users u ON u.id = p.user_id"`
	}
	Where struct {
		_ gosql.Column `sql:"NOT p.is_spam"`
	}
	Filter FilterPosts
	_      gosql.OrderBy `sql:"p.id DESC"`
	Total  int
}
```
```go
err := q.Filter.ParseFilter(`author:"a@b.c",id:>10`) // a "," is OR, a ";" is AND
err = q.Filter.ParseSort("-title")
q.Filter.UserId(filter.EQ, 5)
q.Filter.Limit(20)
```
```sql
SELECT p.id, p.user_id, p.title
FROM posts p
INNER JOIN users u ON u.id = p.user_id
WHERE NOT p.is_spam
AND (u.email = $1 OR p.id > $2)
AND p.user_id = $3
ORDER BY p.title DESC, p.id DESC
LIMIT $4
```

**F3. Total.** The number of all rows that match. It's a second statement with the
same conditions, skipped if the first page isn't full.

```sql
SELECT count(*)
FROM posts p
INNER JOIN users u ON u.id = p.user_id
WHERE NOT p.is_spam
AND (u.email = $1 OR p.id > $2)
AND p.user_id = $3
```

**F4. Update and Delete.** Only the conditions can be used. If there are none
it's an error, unless the query has `gosql.All`.

The rest of the rules are in [RULES.md](RULES.md#10-filters).

## Generated code

- **G1. Drivers.** `pgx`, or `database/sql` with `lib/pq` or `pgx/v5/stdlib`, chosen in
  the config. See section 18 of [RULES.md](RULES.md).
- **G2. Context.** The method takes a `context.Context`.
- **G3. Errors.** A type with the method `Errors() gosql.Errors`, embedded in the
  queries, maps "no rows", constraints and `NOT NULL` columns to the app's errors. A
  function set in the config can construct all of the errors, and it gets everything
  that's known about them. See section 15 of [RULES.md](RULES.md).
- **G4. AfterScan.** Called on a record, and on those nested in it, after it was
  scanned. See section 2 of [RULES.md](RULES.md).
- **G5. RowsAffected.** A field with this name gets the number of rows (U6).
- **G6. Types.** Conversions between Go types and Postgres types, including
  arrays, enums, ranges, `json`, `hstore` and user-defined Go types.
- **G7. Quoting.** Optional quoting of the names in tags, for names that are
  case-sensitive or reserved.
- **G8. Helper methods.** Enabled in the config, `IsWrite() bool` and `IsRead() bool`,
  with any names. Reads can then be sent to a standby. Selects that lock rows, or have
  writes in `With`, are writes.
- **G9. Config.** A YAML file. See section 17 of [RULES.md](RULES.md) for G7 to G9.

## Coverage

"Text" means that the part needs no code of its own, because it's inside of a
tag that is copied into the query.

| Postgres | gosql |
|---|---|
| `WITH`, `RECURSIVE`, `MATERIALIZED` | `With` |
| `SEARCH`, `CYCLE` | not designed yet |
| `DISTINCT`, `DISTINCT ON` | `gosql.Distinct`, `gosql.DistinctOn` |
| output expressions, subqueries, `CASE`, aggregates, casts | text in a record field |
| functions in FROM | `rel:"fn()"` with `Args`, the same in a join, or text in a join |
| `WITH ORDINALITY`, column definitions | text after `fn()` |
| `ONLY`, `TABLESAMPLE`, `ROWS FROM` | text in a join; not in `rel` yet |
| subqueries in FROM, `LATERAL` | `With`, or a query with a `join` tag |
| subqueries in conditions, `EXISTS`, `IN`, `ANY`, `ALL` | query structs in `Where`, `Having`, and joins |
| joins with `ON`, `USING`, `CROSS JOIN` | `gosql.XxxJoin` |
| `NATURAL` joins | raw query |
| `WHERE`, `HAVING` | `Where`, `Having` |
| `GROUP BY`, `ROLLUP`, `CUBE`, `GROUPING SETS` | `gosql.GroupBy` |
| `WINDOW` | `Window` |
| `UNION`, `INTERSECT`, `EXCEPT` | `Union`, `Intersect`, `Except`, each also with `All` |
| `ORDER BY`, `LIMIT`, `OFFSET` | `gosql.OrderBy`, `Limit`, `Offset` |
| `FETCH ... WITH TIES` | `gosql.Fetch` |
| `FOR UPDATE`, `FOR SHARE`, `NOWAIT`, `SKIP LOCKED` | `gosql.ForUpdate`, `gosql.ForShare`, etc. |
| `INSERT ... VALUES`, `DEFAULT` | the record, `gosql.Insert`, `Set` |
| `INSERT ... SELECT` | `Select` |
| `OVERRIDING SYSTEM VALUE` | an identity listed by `gosql.Insert` |
| `ON CONFLICT` | `OnConflict`, without `DO SELECT` (19) for now |
| `RETURNING`, including `OLD` and `NEW` (18) | `gosql.Return` |
| `UPDATE ... SET` | the record, or `Set` |
| `UPDATE ... FROM`, `DELETE ... USING` | `From`, `Using` |
| `WHERE CURRENT OF` | [later](#later), with cursors |
| `MERGE` (15) | `MergeXxx` with `Matched`, `NotMatched`, `NotMatchedBySource` |
| `VALUES`, `TABLE` as a query | raw query |
| `CALL` | `CallXxx` |

## Later

- cursors, including functions and procedures that return a `refcursor`
- `COPY` and batches, with `pgx`
- keyset pagination in filters
- `iter.Seq2` results

## Never

- schema changes and migrations
- relations between Go types that are loaded automatically, as in an ORM
- databases other than Postgres

## Changes from v1

| v1 | v2 |
|---|---|
| `rel:"users:u"` | `rel:"users u"` |
| `sql:"u.email,@lower"` | `sql:"lower(u.email) = lower($)"` |
| `sql:"u.id isin"` | `sql:"u.id = ANY($)"` |
| `sql:"posts:p,p.user_id=u.id"` | `sql:"posts p ON p.user_id = u.id"` |
| `sql:"-u.name:nullslast"` | `sql:"u.name DESC NULLS LAST"` |
| `sql:">address_"` | `sql:"address_*"` |
| `sql:"name,nullempty"` | `sql:"name;nullempty"` |
| `ro`, `wo`, `xf` (deprecated) | `-w`, `-r`, `-f` |
| the `add` option | `Set` with an expression |
| the filter writes `WHERE` | the filter returns a condition |

## Open questions

1. **IN lists.** The draft only has `= ANY($)`, which keeps the SQL constant.
   Is there a need for a real `IN (...)`?
2. **Repeated values.** If several of the queries in `With` need the same value,
   e.g. a tenant's id, it has to be set in each of them.
3. **SELECT without FROM.** Every query needs a table in its "rel" tag, so e.g.
   a recursive query can't start with just `SELECT 1`.
4. **Query structs.** Once the features are nearly done, all of the rules for
   defining them are to be reevaluated together, e.g. `Rows []struct`, and what a
   nested query in `From` or `Join` requires.
