package gosql

// Errors says which errors a query returns in place of those from the database.
// It's returned by the method Errors of a type that is usually embedded in all
// of the queries of a table:
//
//	type PostErrors struct{}
//
//	func (PostErrors) Errors() gosql.Errors {
//		return gosql.Errors{
//			NoRows: blog.ErrNoPost,
//			Constraints: map[string]error{
//				"posts_slug_key": blog.ErrSlugTaken,
//			},
//		}
//	}
//
// The method has to return a literal like this one, so that the tool
// can check that the constraints, and the columns, exist in the database.
type Errors struct {
	// Returned if there's no row to be read.
	NoRows error
	// The errors by the names of the violated
	// constraints, or of the unique indexes.
	Constraints map[string]error
	// The errors by the names of the NOT NULL columns, e.g. "posts.title".
	NotNull map[string]error
	// Called for the errors that are not covered by the
	// other fields. It returns nil for those it doesn't know.
	Other func(info *ErrorInfo) error
}

// ErrorInfo is what's known about an error of a query. It's passed to
// Errors.Other, and to the error constructor from the tool's config, which is
// a function that returns the error to be returned by the query:
//
//	func(info *gosql.ErrorInfo) error
//
// NOTE: SQL, Args, and Query can contain passwords and other sensitive data.
type ErrorInfo struct {
	// The original error.
	Err error
	// The error found by the query's [Errors], or nil.
	Mapped error
	// The query, i.e. the pointer to its struct.
	Query any
	// The name of the query's type.
	Name string
	// One of: SELECT, INSERT, UPDATE, DELETE, MERGE, CALL, RAW.
	Kind string
	// The table, or the function, in the query's "rel" tag.
	// It's empty for a raw query.
	Table string
	// The last statement that was sent to the database, and its arguments. They're
	// empty if the error happened before that, e.g. because of a wrong filter.
	SQL  string
	Args []any
	// The SQLSTATE code of an error from Postgres.
	Code string
	// The name of the violated constraint, or of the unique index.
	Constraint string
	// The column to which an error from Postgres belongs, e.g. "posts.title". Postgres
	// says it only for some of the errors, mainly for those of NOT NULL.
	Column string
}

// Error is returned by a query for an error
// that's not in its [Errors], unless there's an error constructor.
type Error struct {
	// The name of the query's type.
	Query string
	// The original error.
	Err error
}

func (e *Error) Error() string { return e.Query + ": " + e.Err.Error() }

func (e *Error) Unwrap() error { return e.Err }
