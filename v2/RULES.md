# gosql v2: the rules

All of the rules by which a Go struct becomes SQL and Go code, for reviewing them
against the code that's really generated. [FEATURES.md](FEATURES.md) has the
details and examples.

Each section links to its fixtures, i.e. to the structs (**in**) and to the code
that the tool generates from them (**out**). The errors that the tool reports are
in [bad.go](cmd/internal/command/testdata/bad/bad.go) (in) and in
[errors.txt](cmd/internal/command/testdata/bad/errors.txt) (out).

The rules marked with 🔍 are choices that could well have been made differently.
They're listed again [at the end](#to-be-reviewed), with the alternatives. The
ones marked with ⚠️ can lead to a loss of data and need a **close** review.

1. [Structs and tags](#1-structs-and-tags)
2. [Records and columns](#2-records-and-columns)
3. [Select](#3-select)
4. [Conditions](#4-conditions)
5. [Joins and nested queries](#5-joins-and-nested-queries)
6. [Insert](#6-insert)
7. [Update and delete](#7-update-and-delete)
8. [Results of writes](#8-results-of-writes)
9. [Writes in With](#9-writes-in-with)
10. [Filters](#10-filters)
11. [Generated code](#11-generated-code)
12. [Checks](#12-checks)
13. [Functions and procedures](#13-functions-and-procedures)
14. [Merge](#14-merge)
15. [Errors](#15-errors)
16. [Raw queries](#16-raw-queries)
17. [Config](#17-config)
18. [database/sql](#18-databasesql)
19. [To be reviewed](#to-be-reviewed)

## 1. Structs and tags

1. The kind of a query is given by the start of the type's name: `Select`,
   `Insert`, `Update`, `Delete`, `Merge`, `Call`, `Raw`. 🔍
2. One field has the `rel` tag, with the table and its alias: `rel:"users u"`. A
   [raw query](#16-raw-queries) has the `raw` tag in its place.
3. Tags are short pieces of SQL: a name, a column, one expression, or one
   condition. A query inside of another one is a struct, only a raw query is text.
4. `$` in a tag is the value of the field. A name like `$Name` can't be used.
5. Options follow after a `;` and are separated by commas:
   `sql:"name;nullempty,coalesce"`.
6. A clause without values is a directive, `_ gosql.OrderBy`. A clause with values
   is a struct, e.g. `Where`. The order of the fields doesn't matter, the tool
   puts the clauses in the right one.
7. A type is a query only if it has the name, a field with the `rel` or the `raw`
   tag, and no hand-written `Exec`. The others are skipped, so a forgotten tag is
   reported only by the compiler, where `Exec` is called. 🔍
8. Types with `gosql:ignore` in their comment are skipped too.

## 2. Records and columns

In: [select.go](cmd/internal/command/testdata/ok/select.go),
[select_many.go](cmd/internal/command/testdata/ok/select_many.go),
[join.go](cmd/internal/command/testdata/ok/join.go).
Out: [select.sql.go](cmd/internal/command/testdata/ok/select.sql.go),
[select_many.sql.go](cmd/internal/command/testdata/ok/select_many.sql.go),
[join.sql.go](cmd/internal/command/testdata/ok/join.sql.go).

1. The `sql` tag of a record's field is a column or an expression. Fields without
   the tag are not used. A column without a relation gets that of the record, also if
   it has a cast: `role::text` is `u.role::text`. Other expressions are used as they are.
2. A single column needs no struct: `Id int` with `rel:"users.id"`.
3. `AS` renames a column: `count(*) AS posts`.
4. `u.*` on a nested struct stands for its columns from the relation `u`,
   `address_*` for the columns with that prefix, `*` for an embedded struct.
5. A nested pointer is `nil` if an outer join found no row. It needs a field with
   a `NOT NULL` column, by which that's recognized.
6. The options are:

   | Option | Meaning |
   |---|---|
   | `-r`, `-w`, `-s`, `-i`, `-u`, `-f` | not for read, write, select, insert, update, filter |
   | `nullempty` | the zero value is written as `NULL` |
   | `coalesce`, `coalesce(x)` | `NULL` is read as the zero value, or as `x` |
   | `default` | `DEFAULT` is written |
   | `count`, `sum`, `avg`, `min`, `max`, `bool_and`, `bool_or`, `array_agg`, `jsonb_agg` | the aggregate of the column, or of the expression |
   | `distinct` | only with an aggregate: `COUNT(DISTINCT p.user_id)` |

7. If a record's type has the method `func (*T) AfterScan()`, then it's called after its
   row was read, e.g. to compute fields that have no column. That's done everywhere
   where records are read: selects, `Return`, `Result`, calls and raw queries.
   In: [after_scan.go](cmd/internal/command/testdata/ok/after_scan.go).
   Out: [after_scan.sql.go](cmd/internal/command/testdata/ok/after_scan.sql.go).
8. It's called also on nested records, before that of the record that contains them. If a
   nested record is missing, or if none of its columns was read, then it's not called.
9. A method that comes from an embedded record is called only on that one, i.e. not
   twice. It isn't called if the embedded record has no `sql` tag, see 1.
10. With an aggregate `*;count` is `COUNT(*)`, and a `where` tag is its `FILTER`:
    `sql:"*;count" where:"p.views > 0"`. `coalesce` is for the result. What the options
    can't do is an expression, e.g. `string_agg(p.title, ', ')`. 🔍
    In, out: [05_aggregates](cmd/internal/command/testdata/gen/05_aggregates).
11. The result of such an aggregate, except for `count`, can be `NULL` if there's no
    `GROUP BY`, if it has a `where`, or if its column can be `NULL`. The field then needs a
    pointer, or `coalesce`. That's not checked for expressions.
12. Aggregates from options are not written, and can't be filtered by.
10. With `Return` it's called even if only some of the columns are read. The other fields
    have the values that were written.
11. An `AfterScan` with parameters, a result, or a value receiver is an error. 🔍

## 3. Select

In: [clauses.go](cmd/internal/command/testdata/ok/clauses.go),
[limit.go](cmd/internal/command/testdata/ok/limit.go),
[aggregate.go](cmd/internal/command/testdata/ok/aggregate.go).
Out: [clauses.sql.go](cmd/internal/command/testdata/ok/clauses.sql.go),
[limit.sql.go](cmd/internal/command/testdata/ok/limit.sql.go),
[aggregate.sql.go](cmd/internal/command/testdata/ok/aggregate.sql.go).

1. A record, or a value, is one row. If there's none it's `pgx.ErrNoRows`,
   or `sql.ErrNoRows` with [`database/sql`](#18-databasesql).
   `LIMIT 1` is added, unless the query has a limit of its own, or a filter, or if it has
   aggregates without `GROUP BY`. It's not added to nested queries.
2. A slice is many rows. It's replaced, not appended to.
3. A `func(*User) error`, or an interface with one such method, gets the rows one
   after another. If it returns an error the query stops.
4. Fields named `Count`, `Exists` and `NotExists` select just that. 🔍
5. A `Limit` or `Offset` field has its default in the tag, used if the value is
   zero. Zero without a default is no limit. A pointer is passed as it is. 🔍
6. Each window is a field of `Window`, its tag is the name. With `_ gosql.Window` it
   builds on another one that precedes it: `sql:"author"`.
7. Locks are directives: `ForUpdate`, `ForNoKeyUpdate`, `ForShare`, `ForKeyShare`,
   with the options `nowait` and `skip locked`.

## 4. Conditions

In: [where.go](cmd/internal/command/testdata/ok/where.go),
[subquery.go](cmd/internal/command/testdata/ok/subquery.go).
Out: [where.sql.go](cmd/internal/command/testdata/ok/where.sql.go),
[subquery.sql.go](cmd/internal/command/testdata/ok/subquery.sql.go).

1. The value is added at the end of the condition if there's no `$`. A column
   alone, also with a cast, is compared with `=`. 🔍
2. `gosql.Column` is a condition without a value.
3. A struct with a tag has a value for each `$`, in the order of its fields. A struct
   that's a single JSON value has to be a pointer: `*Address`.
4. Conditions are joined with `AND`. A tag with an `OR` is put in parentheses. A
   struct without a tag is a group in parentheses. One named `Or`, or anything with
   the tag `bool:"or"`, is joined with the previous condition by `OR`. More of them
   are numbered: `Or2`. 🔍
5. A struct with a `rel` field is a subquery. Its tag is the part before it:
   `sql:"u.id IN"`. `Exists` and `NotExists` are recognized by their name.

## 5. Joins and nested queries

In: [join.go](cmd/internal/command/testdata/ok/join.go),
[with.go](cmd/internal/command/testdata/ok/with.go).
Out: [join.sql.go](cmd/internal/command/testdata/ok/join.sql.go),
[with.sql.go](cmd/internal/command/testdata/ok/with.sql.go).
Without a list of columns: [relation.go](cmd/internal/command/testdata/ok/relation.go) (in),
[relation.sql.go](cmd/internal/command/testdata/ok/relation.sql.go) (out).

1. A short join is a directive: `_ gosql.LeftJoin` with
   `sql:"posts p ON p.user_id = u.id"`.
2. A join with values is a struct that starts with the directive. `On` has its
   conditions, and `Args` the arguments of a function.
3. A field with the `join` tag is a query that's joined: `join:"left s"`, with the kind
   (`inner`, `left`, `right`, `full`, or `cross`), the name, and the option `lateral`.
   If it has conditions, then it's the first field of a struct with `On`, and can have
   any name, e.g. `Query`. Its type can be named, or not. 🔍
4. Each field of `With` is a query struct, its tag is the name.
5. `RECURSIVE` is added if a query in `With` selects from itself.
6. `Union`, `Intersect` and `Except`, also with `All`, are query structs, executed
   in the order of the fields. `Intersect` can't follow the others.
7. The `rel` field of a select that's only part of another query is never filled, it just
   describes the columns. So it can be named `_`: `_ []Post` with `rel:"posts p"`. 🔍
8. With `_ gosql.Relation` in its place the columns aren't listed, the query selects
   `p.*`. That's for queries that are joined, in `From`, or `Using`, and in `With`. The
   others need the list: computed columns, `GROUP BY`, subqueries in conditions,
   `INSERT` from a select, and set operations. In `Exists` it's `SELECT 1`.
9. In a join `p.*` costs nothing, Postgres drops the columns that aren't used. It can't
   do that for a query in `With` that's used more than once, or `materialized`, so
   there it's better to list the columns of a wide table.

## 6. Insert

In: [insert.go](cmd/internal/command/testdata/ok/insert.go),
[insert_many.go](cmd/internal/command/testdata/ok/insert_many.go),
[with_write.go](cmd/internal/command/testdata/ok/with_write.go),
[list.go](cmd/internal/command/testdata/ok/list.go).
Out: [insert.sql.go](cmd/internal/command/testdata/ok/insert.sql.go),
[insert_many.sql.go](cmd/internal/command/testdata/ok/insert_many.sql.go),
[with_write.sql.go](cmd/internal/command/testdata/ok/with_write.sql.go),
[list.sql.go](cmd/internal/command/testdata/ok/list.sql.go).

1. The `rel` field is what's inserted. Expressions, and columns of other tables,
   are not written.
2. The columns of a nested pointer that's `nil` are `NULL`.
3. A slice is inserted with one parameter for each value. With more than 65535 of
   them it's `gosql.ErrTooManyParams`, the caller has to split the slice. 🔍
4. With `unnest`, `rel:"users u;unnest"`, there's one array for each column. The
   SQL is constant and there's no limit.
5. An empty slice executes nothing, and it's not an error. 🔍
6. `OnConflict` has the target (`Conflict`, `ConflictWhere`, `Constraint`) and the
   action (`Update`, `Set`, `Where`, or `DoNothing`).
7. `Select` inserts the result of a query. The `rel` field is then a
   `gosql.Relation`.
8. `Set`, `From` and `Where` work as in update. `Set` wins over the record. The
   values of many records are in `new`.
9. `gosql.Insert` lists the columns to write, in update it's `gosql.Update`. `"*"`
   stands for those that are written anyway, more can be added: `"*, id"`. The same
   works in `OnConflict` and in merge. The order is that of the record, only in
   `OnConflict` it's that of the list. 🔍
10. A column listed **by name** is written with the record's value in spite of `-w`,
    `-i`, `-u` and `default`. `nullempty` still applies.
11. If a listed column is `GENERATED ALWAYS AS IDENTITY`, `OVERRIDING SYSTEM VALUE`
    is added. 🔍
12. `column = DEFAULT` in `Set` works in all writes. In insert the column is left out,
    the result is the same.

Not checked: inserting given ids doesn't advance the sequence. Later inserts can then
fail with a duplicate key until it's set with `setval`.

## 7. Update and delete

In: [update.go](cmd/internal/command/testdata/ok/update.go),
[delete.go](cmd/internal/command/testdata/ok/delete.go).
Out: [update.sql.go](cmd/internal/command/testdata/ok/update.sql.go),
[delete.sql.go](cmd/internal/command/testdata/ok/delete.sql.go).

1. A record that has the table's primary key is always matched by it. The key is
   read from the database when the code is generated. 🔍
2. `gosql.Key` names other columns to match by: `sql:"tenant_id, number"`. The
   primary key isn't written even then.
3. `Where` adds conditions to the key. If it has an `OR` it's in parentheses.
4. Without a key and without `Where`, `gosql.All` is required.
5. `Set` is for what isn't just a value of the record. It wins over the record.
6. `From`, or `Using` in delete, starts with a table or with a query, and continues
   with joins. The first query has just its name in the `sql` tag, as in `With`. What
   uses the written table belongs in `Where`. 🔍
7. In delete the `rel` field says what to delete, it's not the result. 🔍
8. Many records are matched by their keys. Their values are in `new`, or in `keys`
   in delete, which has only the keys. If a key is there twice, only one of the
   records is written, without an error.
9. `gosql.Update` lists the columns to write, see 6.9 and 6.10. It can't list those by
   which the record is matched, nor an `ALWAYS` identity. The primary key can be
   listed if the record is matched by `gosql.Key`.
10. With many records `new` has also the values of the columns that aren't listed, so
    that the conditions can use them. All of them are sent to the database. 🔍

## 8. Results of writes

In and out: the same as in 6 and 7.

1. `gosql.Return` lists the columns that are read back into the record, `*` are
   all of the record's columns. 🔍
2. `Result` is for reading them into something else.
3. `RowsAffected` gets the number of rows. It can't be used with the other two.
4. In update and delete, `Return` needs a key. With many records `ord` tells which
   record a row belongs to.
5. If nothing matches, then `Return` with one record is `pgx.ErrNoRows`. Without
   `Return` an update, or a delete, that matches nothing is not an error,
   `RowsAffected` is for those who need to know.

## 9. Writes in With

In: [with_write.go](cmd/internal/command/testdata/ok/with_write.go).
Out: [with_write.sql.go](cmd/internal/command/testdata/ok/with_write.sql.go).

1. The kind is given by the name of the type, or, if it has none, by that of the
   field: `Insert`, `Update`, `Delete` or `Merge`, alone or followed by a capital letter, a
   digit or an underscore. `Deleted` is a select. 🔍
2. Only the main query returns something to Go. In `With`, `Return` and `Result`
   say which columns the other queries can use.
3. All of the slices need `unnest`. An empty one doesn't skip the statement.
4. Only the outermost `With` can have queries that write.
5. Not checked: the queries don't see each other's changes in the tables, and a row
   should be written only once.

## 10. Filters

In: [filter.go](cmd/internal/command/testdata/ok/filter.go).
Out: [filter.sql.go](cmd/internal/command/testdata/ok/filter.sql.go).
The runtime part: [filter](filter/filter.go).

1. A filter is a type whose name starts with `Filter` and that embeds
   `filter.Params`. It has one record with a `rel` tag.
2. The end-user's part is always in its own parentheses. Conditions added in Go are
   always joined with `AND`, whichever were added first. If the query's own `Where`
   has an `OR`, it's in parentheses too.
3. The keys are the names from the `json` tags, those of nested fields are joined
   with dots. All of that [can be changed](#17-config). Fields with `json:"-"`, or with the option `-f`, have no key. 🔍
4. `Extra` has columns that aren't in the record. A select query in the same
   package has to join their tables, it's needed for checking them.
5. There's no `Init()`. The generated `ParseFilter` and `ParseSort` know the
   columns.
6. Wrong input is an error when it's parsed: unknown keys, values of the wrong
   type, and operators that the column doesn't support. It's a `*filter.Error` with
   the key, or an error from `fql` if the syntax is wrong.
7. A value has the same form as in the record's JSON. A time can also be `d` and
   the number of seconds. For other types a parser can be configured, its error is
   found by `errors.Is` and `errors.As`.
8. Each column has a typed method, `OrgId(op filter.Op, v int)`. For a pointer,
   `nil` is `IS NULL`. If the name is taken, e.g. by `Limit`, it's `LimitColumn`. 🔍
9. `TextSearch` is generated only if the filter has `gosql.TextSearch`. It finds the
   rows with all of the words, or with words that start with them. 🔍
10. The table and the alias of the filter and of the query have to be the same, and
    the query has to join everything that the filter uses.
11. `Total` gets the number of all rows. It's a second statement, with the same
    conditions. It's skipped if the first page isn't full. 🔍
12. The query's `OrderBy` follows the end-user's sort. It's the default order, and
    it keeps the pages stable if there are equal values.
13. Columns that can be `NULL` are sorted with `NULLS LAST`, in both directions. 🔍
14. "Not equal", i.e. `:!`, is `<>`, so rows with `NULL` are not found by it. 🔍
15. `Limit(0)` is no limit. There's no maximum, that's up to the program. 🔍
16. In update and delete only the conditions can be used. A sort order or a limit
    is `filter.ErrPaging`, no conditions are `filter.ErrEmpty`, unless the query has
    `gosql.All`.
17. A filter can't be used in insert, in nested queries, with `Union` etc., with
    the query's own `Limit`, or if many records are written.

## 11. Generated code

1. The code for `user.go` is in `user.sql.go`.
2. Each query has the method `Exec(ctx context.Context, c pgxdb.Conn) error`. With
   [`database/sql`](#18-databasesql) it's a `sqldb.Conn`.
3. The SQL is a constant. It's put together at run time only for slices without
   `unnest`, and for filters.
4. The lines of SQL are indented to match the Go code. If a `SELECT`, an `INSERT`, or
   `RETURNING` has more than one column, then each is on its own line, with the comma
   in front. The same goes for windows, and for what follows `SET`. The values of an
   inserted row are on one line. The parts of a window, e.g. `ORDER BY`, are on one
   line only if there are at most two of them, with no more than 60 columns together. 🔍
   Keywords are in capitals, also those that look like functions, e.g. `COALESCE` and
   `ANY`, and so are `COUNT(*)` and the aggregates from options. The names of other
   functions and of types aren't, and neither are `true` and `false`. The text of a tag
   is copied as it is.
5. A call with many arguments has one per line. 🔍
6. A record with optional nested pointers is scanned through a `dest` slice with an
   item for each column. Those of a missing record are left `nil`. A single record is
   still read with `QueryRow`, the slice is then inside of a `pgxdb.ScanFunc`.
7. If the variable for a record takes more than one line, then blank lines separate it
   from the scan, or from the query, and the scan from the use of the result.
8. The variable with the value of a limit is `limit`. If there are more, they're `limit1`,
   `limit2` etc., in the order of the parameters. It's the same for `offset`.

## 12. Checks

1. Each statement is prepared by a real database when the code is generated,
   and so is each of the nested queries.
2. The Go types have to fit the types of the parameters and columns.
3. A column that can be `NULL` needs a type that can too, or `coalesce`. That's
   known also for outer joins, and for columns of nested queries.
4. The errors are reported at the Go field that has the wrong tag.

## 13. Functions and procedures

In: [func.go](cmd/internal/command/testdata/ok/func.go).
Out: [func.sql.go](cmd/internal/command/testdata/ok/func.sql.go).

1. A name followed by `()` in a tag is a function, or a procedure:
   `rel:"org_stats() s"`. `Args` has its arguments. 🔍
2. The tag of an argument is the name of the parameter: `sql:"_from"`. The full
   form is for expressions: `_org_id => o.id`, or `_from => $::date`.
3. The name can be left out if there's one argument, or if the parameters have no
   names. The arguments are then passed in the order of the fields.
4. A parameter with a default can be left out. That's decided when the code is
   generated, at run time `nil` is `NULL`, not the default.
5. `VARIADIC` is added by the tool. Postgres then needs all of the parameters, even
   those with defaults.
6. `Call` is for a function, or a procedure, on its own. It has no other clauses. The
   tool finds out if it's `SELECT` or `CALL`. 🔍
7. `Select` is for a function that's used as a table, with all of the other clauses.
   That works in nested queries too.
8. A joined function without conditions is joined `ON true`. Its arguments can use
   the tables that precede it. The first item of `From`, or `Using`, can be a
   function too.
9. The output parameters of a procedure are read by their names. Those that aren't
   in the result are skipped.
10. If there are more functions with the same name then Postgres chooses one. If
    the Go type doesn't fit it, a cast is needed: `id => $::int4`.
11. It's not known which columns of a function can be `NULL`, so it's not checked. A
    `NULL` that the type can't hold is an error when the query is executed. 🔍
12. A procedure that commits can't be called inside of a transaction. That's not
    checked, only the method's comment says it.
13. A single value needs a function with a single column. For one of more columns
    use a struct. 🔍

## 14. Merge

In: [merge.go](cmd/internal/command/testdata/merge/merge.go).
Out: [merge.sql.go](cmd/internal/command/testdata/merge/merge.sql.go).
Errors: [bad.go](cmd/internal/command/testdata/badmerge/bad.go) (in),
[errors.txt](cmd/internal/command/testdata/badmerge/errors.txt) (out).

1. The branches are `Matched`, `NotMatched` and `NotMatchedBySource`, numbered if
   there are more of the same. For each row the first one that applies is used, so
   here the order of the fields matters. 🔍
2. A branch is a directive, or a struct if it has also `Where` or `Set`. It has
   exactly one action: `Update` and/or `Set`, `Insert` and/or `Set`, `Delete`, or
   `DoNothing`.
3. `"*"` stands for all of the written columns, in an update without those of the
   key. More can be added by name, see 6.9 and 6.10. `Set` wins over the record.
4. Records are matched by the primary key, or by `gosql.Key`. `On` adds conditions,
   or it replaces the key if the record has none.
5. `Using` has the source if there are no records: a table, a query, or a function,
   followed by joins. It needs `On`, and the columns are written by `Set`.
6. `NotMatchedBySource` needs `Where`, or `gosql.All`. Without them it would affect
   the rest of the table.
7. ⚠️ `NotMatchedBySource` needs `unnest`, and an **empty slice is executed**, in all
   other cases it isn't. That's how the last item of a list can be removed, but it
   also means that a slice that's empty by mistake deletes everything in the
   scope of `Where`, or the whole table with `gosql.All`. 🔍
8. `Return` sets the fields of the records. Rows that belong to no record are
   skipped, and so are the records for which nothing was done.
9. `Result` can have `merge_action()`. `RowsAffected` works too.
10. It needs Postgres 15, and 17 for `NotMatchedBySource`, `Return`, `Result`, and
    in `With`. The tool checks the version of the database that it uses.

Not checked:

- A condition for the source, e.g. `s.import_id = 7`, belongs in the source's query.
  In `On` it makes the other rows "not matched", so they're inserted.
- If more records match the same row, it's an error of Postgres.
- New rows aren't always inserted in the order of the slice. `Return` still sets the
  right ids.
- More merges at the same time can end with a unique violation. If it's enough to
  insert or update, then `OnConflict` is safer.
- The values of all branches have to be valid, also of those that aren't used.
  E.g. an empty string for an enum is an error.

## 15. Errors

In: [errors.go](cmd/internal/command/testdata/ok/errors.go), and with a constructor
[custom.go](cmd/internal/command/testdata/custom/custom.go),
[apperr.go](cmd/internal/command/testdata/custom/apperr/apperr.go).
Out: [errors.sql.go](cmd/internal/command/testdata/ok/errors.sql.go),
[custom.sql.go](cmd/internal/command/testdata/custom/custom.sql.go).

1. A field whose type has the method `Errors() gosql.Errors` maps the query's errors.
   It's usually embedded, and shared by the queries of a table. The code that
   executes the query has nothing to do with it. The generated code handles
   an error where it's returned, not in a `defer`.
2. `NoRows`, `Constraints` and `NotNull` are the errors for these cases. `Other` is a
   function for the rest, it returns `nil` for what it doesn't know.
3. A mapped error is returned exactly as it is, so it can be compared with `==`.
4. Any other error is a `*gosql.Error` with the name of the query. The original one
   is found by `errors.Is` and `errors.As`, but not by `==`. That includes
   `pgx.ErrNoRows`, `gosql.ErrTooManyParams` and the errors of a filter. 🔍
5. An error constructor is one function for the whole project, set in the config:
   `func(info *gosql.ErrorInfo) error`. It gets every error, also the mapped ones, and
   what it returns is what the query returns. It replaces 3 and 4.
6. The `gosql.ErrorInfo` has the original and the mapped error, the query, its name,
   kind and table, the SQL and the arguments that were sent, and the code, the
   constraint and the column from Postgres. **It can contain sensitive data.**
7. If the constructor returns `nil`, then 3 and 4 apply. The error can't get lost. 🔍
8. The error of the user's own iterator is returned as it is.
9. The tool checks that the constraints, the unique indexes, and the `NOT NULL`
   columns exist. So `Errors` has to return a literal with constants for the names.
   A constraint that's `INITIALLY DEFERRED` is an error, it fails only in `COMMIT`.
10. The constructor is set in the [config](#17-config), or by the flag
    `-error.constructor`.

Not checked:

- For a partitioned table Postgres reports the partition's name in place of the
  table's, for a unique index and for `NOT NULL`. A `CHECK` keeps its name.
- A trigger, or a function, can raise an error with a constraint that doesn't exist.
  That's for `Other`.

## 16. Raw queries

In: [raw.go](cmd/internal/command/testdata/ok/raw.go),
[author_stats.sql](cmd/internal/command/testdata/ok/author_stats.sql).
Out: [raw.sql.go](cmd/internal/command/testdata/ok/raw.sql.go).

1. `raw:"stats.sql"` is a file with the SQL of the whole query. Its path is relative to
   the Go file. A tag that doesn't end with `.sql` is the SQL itself. 🔍
2. The file is needed only when the code is generated, the SQL is copied into it.
3. The tag of an argument in `Args` is its placeholder: `sql:"$1"`. It can be left out
   if there's only one argument. Each placeholder needs a field, and the other way
   around. 🔍
4. The columns are matched with the fields by name. Each column needs a field, and
   the other way around. The names have to be unique, so `u.*` can't be used, but a
   prefix like `user_*` can. 🔍
5. The SQL is used as it's written. Only a `;` at the end, and the comments around it,
   are left out. In `With` the placeholders get other numbers.
6. Other than `Args`, only `RowsAffected` and the field with `Errors` can be used. All
   of the other clauses belong in a query that has the raw one in its `With`.
7. A raw query can be nested only in `With`. If it writes, then the field, or its type,
   has to have the name of a write, see 9.1. Otherwise Postgres reports a syntax
   error.
8. A query without a result has `_ gosql.Relation`. For statements that are neither a
   select nor a write, the name starts with `Raw`.
9. The errors in a file are reported with its name and line.

Not checked:

- Whether an outer join, or an expression, makes a column `NULL`. Only a column that's
  nullable in its table is reported.
- Whether the name of the outermost query matches what the SQL does.
- What `ANALYZE`, `REFRESH`, `CREATE` and other such statements refer to. Postgres
  checks only their syntax when they're prepared.
- `ORDER BY` of a raw query in `With` doesn't order the rows of the main query.

## 17. Config

In: [custom](cmd/internal/command/testdata/custom),
[quoted.go](cmd/internal/command/testdata/quoted/quoted.go).
Out: [method.sql.go](cmd/internal/command/testdata/custom/method.sql.go),
[quoted.sql.go](cmd/internal/command/testdata/quoted/quoted.sql.go).

1. The config is `.gosql.yaml` in the root of the git project, or the file of the flag
   `-c`. All of it is optional, a flag takes precedence, an unknown key is an error:

   ```yaml
   database: postgres:///shop?sslmode=disable
   driver: pgx                                  # or database/sql
   packages:                                    # default: the current one
     - ./app/...
   output_file_name: "%.sql.go"
   quote_names: false

   conn_type: example.com/shop/app.Querier      # default: pgxdb.Conn, sqldb.Conn
   methods:                                     # default: none
     is_write: IsWrite
     is_read: IsRead

   filter:
     key_tag: json
     key_separator: "."                         # or "_", or ""
     key_base_only: false                       # true: "total", not "stats.total"
     parsers:
       - example.com/shop/order.ParseStatus     # func(string) (Status, error)

   error_handling:
     constructor: example.com/shop/apperr.New   # func(*gosql.ErrorInfo) error
   ```

2. The packages are directories, files, or patterns of the `go` command. Those in the
   config are relative to its file. Arguments replace them: `gosql user.go`.
3. For a file only its own code is generated. An error in another file of the package
   doesn't matter.
4. `quote_names` quotes the names in the tags. A name is quoted if it's alone, or the
   first thing of a condition, of an assignment, or of an item in a list. In
   `views = views + $` it's only the first one. Tables, aliases and names after `AS` are
   quoted too. The other names in an expression are not, and a raw query isn't
   changed. 🔍
5. `conn_type` needs the methods of `pgxdb.Conn`, or of `sqldb.Conn`. It can have more
   of them.
6. The methods say whether a query writes, or locks rows, i.e. whether a standby can't
   execute it. That's known from the kind, and for selects from the plan, which
   Postgres makes without executing the query.
7. A select with a `VOLATILE` function in `rel`, or in a join with `Args`, is a write.
   Functions are volatile unless they're declared as `STABLE` or `IMMUTABLE`. 🔍
8. If it's not known, e.g. for `SHOW`, or for a name that starts with `Raw`, then the
   query is a write.
9. A method that's written by hand is not generated.
10. A parser is used for all of the fields with the type of its result, or with a
    pointer to it. There can be only one for a type.

Not checked:

- Functions inside of expressions, e.g. `nextval('x')`, or in the text of a join. If they
  write, then the method has to be written by hand. Otherwise a standby returns an error.

## 18. database/sql

In: [sqldb.go](cmd/internal/command/testdata/sqldb/sqldb.go).
Out: [sqldb.sql.go](cmd/internal/command/testdata/sqldb/sqldb.sql.go).

1. `driver: database/sql` changes only the generated code. The structs and the SQL are
   the same, and the tool itself still uses `pgx` to check them.
2. The code works with `lib/pq` and with `pgx/v5/stdlib`. It's the same for both.
3. Values that `database/sql` can't convert with both of them are converted to text, or
   from it, by the types of `pgx`: `sqldb.Arg("text[]", v)`, `sqldb.Into("jsonb", &v)`.
   That's arrays, JSON, intervals, ranges, `time`, and a `[16]byte` for `uuid`.
4. A type with its own `Value`, or `Scan`, is passed as it is. Only `time` is always
   converted to text first, because `lib/pq` returns it as a `time.Time`.
5. The same Go types can be used as with `pgx`. In addition, there can be arrays of
   enums, and of other types that `pgx` doesn't know. 🔍
6. `ErrorInfo.Args` has the text of the converted values, i.e. what was sent.
7. An optional nested record needs a second scan of each row, to find out if its
   key is `NULL`.
8. All of the queries of a package have the same driver.

Not checked:

- `RowsAffected` of a `MERGE` is always 0 with `lib/pq` (as of 1.12.3), because it doesn't
  know the statement. With `pgx/v5/stdlib` it's right.

## To be reviewed

**Closely, because data can be lost:**

| Rule | The choice | Alternatives |
|---|---|---|
| ⚠️ 14.7 | an empty slice deletes everything in the scope of `NotMatchedBySource` | an error, unless a field or a directive allows it; an error only for a `nil` slice; not executing it, as elsewhere |

The others:

| Rule | The choice | Alternatives |
|---|---|---|
| 1.1, 9.1 | the kind is given by the name | a directive; a separate name for a select that writes in `With` |
| 1.7 | a struct without the tag is skipped | an error |
| 2.10 | aggregates are options, with a `where` tag | only expressions, as in `Having` and `OrderBy` |
| 2.11 | `AfterScan` can't return an error | it can, and the query returns it |
| 3.4 | `Count`, `Exists` are recognized by the field's name | directives |
| 3.5 | zero is no limit, or the default | only pointers; an error |
| 4.1 | the value is added at the end | always require `$` |
| 4.4 | `Or`, `Or2` are recognized by the field's name | only the `bool` tag |
| 5.3, 7.6 | the `join` tag for a joined query, and `On` for the conditions | a directive next to the query; the conditions next to the query |
| 5.7 | `_ []struct{...}` for the columns of a nested query | the columns directly in the query |
| 6.3 | an error for too many parameters | splitting the slice; always `unnest` |
| 6.5 | an empty slice is not an error | an error |
| 6.9 | `gosql.Insert` and `gosql.Update` list the columns | separate `Force` and `Default` |
| 6.11 | naming the identity is enough to override it | a directive, as `Override` in v1 |
| 7.1 | the primary key is found in the database | an option in the tag |
| 7.7 | the `rel` field of delete is the input | it receives the deleted rows |
| 7.10 | the values of columns that aren't listed are sent too | only the listed ones, the others can't be used in conditions |
| 8.1 | `Return` and `Result` are two different things | only one of them |
| 10.3 | keys from the `json` tags | a tag of their own |
| 10.8 | a method for each column | only for selected ones; only `=` |
| 10.9 | words are matched by their start, language `simple` | `websearch_to_tsquery`; a configurable language |
| 10.11 | `Total` is a second statement | `count(*) OVER ()`; a separate query, as in v1 |
| 10.13 | `NULLS LAST` always | the default of Postgres |
| 10.14 | `<>` | `IS DISTINCT FROM` |
| 10.15 | no maximum for the limit | a maximum in the filter's struct |
| 11.4, 11.5 | the formatting of SQL and of calls | |
| 13.1 | `()` in the tag | `@name`; only `Args` |
| 13.6 | `Call` is also for functions | only for procedures |
| 13.11 | `NULL` from a function isn't checked | always require a pointer or `coalesce` |
| 13.13 | a struct for one of more columns | `rel:"claim_jobs().id j"` |
| 14.1 | the branches are recognized by the field's name | directives |
| 15.4 | errors have the query's name, so `==` doesn't work for them | returning them as they are |
| 15.7 | `nil` from the constructor doesn't hide the error | the query returns `nil` |
| 16.1 | the SQL is in a file | a method that returns the SQL |
| 16.3 | the placeholders are in the tags | the order of the fields |
| 16.4 | a column without a field is an error | ignoring it |
| 17.4 | only some of the names are quoted | all or none of them |
| 17.7 | a volatile function is a write | it's a read; an option in the tag |
| 18.5 | arrays of enums only with `database/sql` | convert them to text also with `pgx` |

Known limits that belong to the same review:

- `new` has only the columns that are written. A record can't have a value that's
  used just to find something, e.g. a product's code instead of its id.
- A record with the primary key can't be merged by an expression in `On` alone.
- If more queries in `With` need the same value, it has to be set in each of them.
- Every query needs a table, a `SELECT` without `FROM` has to be a raw query.
