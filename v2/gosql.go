// Package gosql defines the directives that are used together with the
// cmd/gosql tool to describe SQL queries as Go structs. The directives have no
// values, what they add to a query is the SQL in their "sql" tags.
package gosql

import (
	"errors"
)

// ErrTooManyParams is returned by a query that writes many rows if they have
// more values than the 65535 parameters that a statement can have. The rows have to
// be split, or the "rel" tag needs the option "unnest".
var ErrTooManyParams = errors.New("gosql: too many parameters, split the rows or use unnest")

// Column is a condition that doesn't need a value, e.g.
//
//	Where struct {
//		_ gosql.Column `sql:"u.name IS NOT NULL"`
//	}
type Column struct{}

// The joins are used in a field named Join. The
// tag is the SQL that follows the JOIN keyword, e.g.
//
//	Join struct {
//		_ gosql.LeftJoin `sql:"posts p ON p.user_id = u.id"`
//	}
//
// A join with a longer condition, or with values, is a struct. It starts with
// the directive, and On has the conditions, with the same rules as in Where:
//
//	Join struct {
//		Post struct {
//			_  gosql.LeftJoin `sql:"posts p"`
//			On struct {
//				_     gosql.Column `sql:"p.user_id = u.id"`
//				Since time.Time    `sql:"p.created_at >="`
//			}
//		}
//	}
//
// A query to be joined needs no directive, but a "join" tag, with the kind of the
// join and the name of the query: "inner p", "left p", "right p", "full p", or
// "cross p". The option "lateral" lets it use the relations that precede it:
//
//	Join struct {
//		LastPost struct {
//			_     gosql.Relation `rel:"posts p"`
//			Where struct {
//				_ gosql.Column `sql:"p.user_id = u.id"`
//			}
//			_ gosql.OrderBy `sql:"p.id DESC"`
//			_ gosql.Limit   `sql:"1"`
//		} `join:"left lp;lateral"`
//	}
//
// If it has conditions, then it's the first field of a struct with On.
type (
	InnerJoin struct{}
	LeftJoin  struct{}
	RightJoin struct{}
	FullJoin  struct{}
	CrossJoin struct{}
)

// OrderBy adds the ORDER BY clause, e.g.
//
//	_ gosql.OrderBy `sql:"u.name DESC NULLS LAST, u.id"`
type OrderBy struct{}

// Limit adds the LIMIT clause with a constant, e.g.
//
//	_ gosql.Limit `sql:"10"`
//
// For a limit that's set at run time use a field named Limit.
type Limit struct{}

// Offset adds the OFFSET clause with a constant, e.g.
//
//	_ gosql.Offset `sql:"10"`
//
// For an offset that's set at run time use a field named Offset.
type Offset struct{}

// Distinct adds DISTINCT to a select. It has no tag.
type Distinct struct{}

// DistinctOn adds DISTINCT ON with the columns, e.g.
//
//	_ gosql.DistinctOn `sql:"p.user_id"`
type DistinctOn struct{}

// GroupBy adds the GROUP BY clause, e.g.
//
//	_ gosql.GroupBy `sql:"u.id"`
type GroupBy struct{}

// The directives of a window. Each of the windows is a field of the
// struct Window, the tag is the window's name:
//
//	Window struct {
//		Recent struct {
//			_ gosql.PartitionBy `sql:"p.user_id"`
//			_ gosql.OrderBy     `sql:"p.id DESC"`
//			_ gosql.Frame       `sql:"ROWS 6 PRECEDING"`
//		} `sql:"recent"`
//	}
//
// A window can build on one of those that precede it. The tag of the
// directive Window is then the other one's name.
type (
	Window      struct{}
	PartitionBy struct{}
	Frame       struct{}
)

// The locking clauses. The tag is the relation whose rows are locked, with the
// options "nowait" and "skip locked". Without a tag it's all of them, e.g.
//
//	_ gosql.ForUpdate `sql:"p;skip locked"`
type (
	ForUpdate      struct{}
	ForNoKeyUpdate struct{}
	ForShare       struct{}
	ForKeyShare    struct{}
)

// Relation is the relation of a query that has no record: an INSERT from another
// query, an UPDATE that only has Set, or a DELETE that only has conditions. It's
// also the first item of From, or Using.
//
// And it's used in queries that don't list their columns. In Exists, or NotExists,
// the columns aren't needed. A query that's joined, or in With, selects all of
// them, i.e. "p.*". For example:
//
//	NotExists struct {
//		_     gosql.Relation `rel:"posts p"`
//		Where struct {
//			_ gosql.Column `sql:"p.user_id = u.id"`
//		}
//	}
type Relation struct{}

// Key names the columns by which an UPDATE, a DELETE, or a MERGE, matches
// the record with its row, instead of by the primary key, e.g.
//
//	_ gosql.Key `sql:"tenant_id, number"`
type Key struct{}

// All says that an UPDATE, or a DELETE, without any
// conditions is intended, or a MERGE with a NotMatchedBySource without them. It
// has no tag.
type All struct{}

// TextSearch is the column, of the type tsvector, for
// the full text search of a filter, e.g.
//
//	_ gosql.TextSearch `sql:"u.document"`
type TextSearch struct{}

// Return adds the RETURNING clause. The listed columns are read into the
// fields of the written record. The columns are those from the tags of the
// record's fields, "*" stands for all of them, e.g.
//
//	_ gosql.Return `sql:"id, created_at"`
//
// To read them into something else use a field named Result.
type Return struct{}

// The directives of the struct OnConflict. The columns with the unique index
// are listed by Conflict, together with the predicate of a partial index in
// ConflictWhere, or else the constraint is named by Constraint.
//
// Update lists the columns to be overwritten with the new values, "*" stands
// for all of those that are written except for the ones in Conflict, others can
// be added to it: "*, note". In a query that updates a record it lists the
// columns to be written, see Insert. DoNothing has no tag. The structs Set and Where are for what Update can't do:
//
//	OnConflict struct {
//		_   gosql.Conflict `sql:"warehouse_id, sku"`
//		_   gosql.Update   `sql:"note, updated_at"`
//		Set struct {
//			_ gosql.Column `sql:"quantity = s.quantity + EXCLUDED.quantity"`
//		}
//		Where struct {
//			_ gosql.Column `sql:"s.updated_at < EXCLUDED.updated_at"`
//		}
//	}
type (
	Conflict      struct{}
	ConflictWhere struct{}
	Constraint    struct{}
	Update        struct{}
	DoNothing     struct{}
)

// The directives that, together with Update and DoNothing, are the actions of a
// MERGE. Insert lists the columns, "*" stands for all of those that are written.
// Delete has no tag. They're either the type of a branch, or in its struct:
//
//	NotMatched         gosql.Insert `sql:"*"`
//	NotMatchedBySource struct {
//		Where struct {
//			OrderId int `sql:"i.order_id"`
//		}
//		_ gosql.Delete
//	}
//
// Insert, and Update, can also be used in a query that inserts, or updates, a
// record. A column that's listed by name is written with the record's value in
// spite of the options "-w", "-i", "-u" and "default" of its field:
//
//	Orders []*Order     `rel:"orders o;unnest"`
//	_      gosql.Insert `sql:"*, id, created_at"`
type (
	Insert struct{}
	Delete struct{}
)
