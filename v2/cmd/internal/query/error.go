package query

import (
	"fmt"
	"go/types"
	"strconv"
	"strings"

	"github.com/frk/gosql/v2/cmd/internal/errors"
)

// Error is an error in how a query struct is written.
type Error struct {
	Code ErrorCode
	// The field with the error, or the query struct itself.
	Field *Field
	// The part of the tag that's wrong, may be empty.
	Value string
}

func (e *Error) Error() string {
	return errors.String(e.Code.ident(), e)
}

// FileAndLine returns the field's position in the "file:line" format.
func (f *Field) FileAndLine() string {
	return f.Pos.Filename + ":" + strconv.Itoa(f.Pos.Line)
}

// Label returns the name for the field to be used in
// error messages: its path, or, if it's blank, its type.
func (f *Field) Label() string {
	if f.Path == "_" || strings.HasSuffix(f.Path, "._") {
		name := func(p *types.Package) string { return p.Name() }
		return types.TypeString(f.Type, name)
	}
	return f.Path
}

type ErrorCode uint

const (
	_ ErrorCode = iota

	ERR_FIELD_UNKNOWN        // the query struct's field has no known meaning
	ERR_REL_MISSING          // no field with a "rel" tag
	ERR_REL_DUPLICATE        // more than one field with a "rel" tag
	ERR_REL_TAG              // not a table with an optional alias
	ERR_REL_COLUMN           // not a table's column with an optional alias
	ERR_REL_TYPE             // a function or interface that's not an iterator
	ERR_REL_EMPTY            // the record has no columns
	ERR_TAG_EMPTY            // options without a column
	ERR_TAG_COMMA            // "," used in place of ";"
	ERR_OPTION_UNKNOWN       // unknown option
	ERR_COALESCE_TYPE        // no literal for the type's zero value
	ERR_AGGREGATE_MISSING    // "distinct", or the tag "where", without an aggregate
	ERR_AGGREGATE_DUPLICATE  // more than one aggregate
	ERR_STRUCT_TYPE          // Where, Join, or a group, is not a struct with fields
	ERR_TAG_MISSING          // condition, or directive, without a tag
	ERR_BOOL_TAG             // not "or", or it's on the first condition
	ERR_GROUP_NAME           // "And" with the bool tag "or", or "Or" as the first condition
	ERR_NO_VALUE             // "$" in a tag that has no value
	ERR_VALUE_COUNT          // the numbers of "$" and of fields don't match
	ERR_FIELD_UNEXPORTED     // the field of another package's type is not accessible
	ERR_NESTED_TYPE          // "*" on something other than a struct
	ERR_NESTED_RECURSIVE     // the struct contains itself
	ERR_AFTER_SCAN           // the method has the wrong signature
	ERR_JOIN_TYPE            // neither a join directive nor a query to be joined
	ERR_JOIN_FIELD           // a join's field other than Args and On
	ERR_JOIN_TAG             // "join" tag without the kind, or the name
	ERR_CLAUSE_DUPLICATE     // more than one of the same clause
	ERR_LIMIT_TYPE           // not an integer or a pointer to one
	ERR_LIMIT_DEFAULT        // not a number, or the field is a pointer
	ERR_AGGREGATE_TYPE       // Count is not an integer, or Exists not a bool
	ERR_CLAUSE_AGGREGATE     // clause that makes no sense with Count or Exists
	ERR_WITH_NAME            // the tag of a query in With is not a name
	ERR_COLUMN_UNNAMED       // expression without a name in a query in With
	ERR_INTERSECT_ORDER      // Intersect after another set operation
	ERR_REL_NO_COLUMNS       // gosql.Relation where the columns have to be listed
	ERR_SUBQUERY_TAG         // subquery without an operator
	ERR_SUBQUERY_COUNT       // more than one "$" for a subquery
	ERR_JOIN_CONDITION       // missing condition, or one on a cross join
	ERR_DISTINCT_TAG         // Distinct with a tag
	ERR_LOCK_RELATION        // not the name of a relation
	ERR_NULLEMPTY_TYPE       // the zero value can't be recognized
	ERR_NESTED_KIND          // a query that writes nested in another one
	ERR_WITH_UNNEST          // many records without unnest, but With writes
	ERR_WITH_AFFECTED        // RowsAffected in With
	ERR_INSERT_CLAUSE        // Select together with Set, From or Where
	ERR_SET_COLUMN           // an assignment in an INSERT that's not to a single column
	ERR_RETURN_FROM          // Return of many inserted records with From or Where
	ERR_RETURN_ALL           // "*" of a Return without a record
	ERR_FILTER_RECORD        // the "rel" field of a filter is not a single record
	ERR_FILTER_KEY           // the key of a column can't be used in a filter
	ERR_FILTER_KEY_DUPLICATE // two columns with the same key
	ERR_FILTER_NESTED        // a filter in a nested query, or in an INSERT
	ERR_FILTER_REL           // the filter is for another table
	ERR_FILTER_CLAUSE        // a clause that can't be used with a filter
	ERR_TOTAL                // Total can't be used with the query
	ERR_WRITE_TYPE           // the written field is not a record or a slice
	ERR_INSERT_SELECT        // gosql.Relation without Select, or the other way around
	ERR_UNNEST_ONE           // unnest with a single row
	ERR_CONFLICT_ACTION      // not exactly one action in OnConflict
	ERR_CONFLICT_TARGET      // both Conflict and Constraint
	ERR_COLUMN_LIST          // not a list of columns
	ERR_RETURN_CONFLICT      // Return with rows that may be skipped
	ERR_RESULT_TARGET        // one row inserted but many in Result, or the other way around
	ERR_RETURN_RESULT        // both Return and Result
	ERR_RETURN_COLUMN        // the record has no such column
	ERR_AFFECTED_TYPE        // RowsAffected is not an integer
	ERR_AFFECTED_RESULT      // RowsAffected together with Return or Result
	ERR_KEY_LIST             // the tag of Key is not a list of columns
	ERR_FROM_FIRST           // the first item of From or Using is not a table or a query
	ERR_ARGS_FUNC            // Args but the tag has no "()"
	ERR_ARG_VALUE            // the expression of an argument doesn't use the value
	ERR_CALL_FUNC            // the "rel" tag of a call has no "()"
	ERR_CALL_CLAUSE          // a clause in a call
	ERR_CALL_NESTED          // a call nested in another query
	ERR_MERGE_EMPTY          // a MERGE without branches
	ERR_MERGE_ACTION         // not exactly one action, or one that the branch can't have
	ERR_MERGE_SOURCE         // both records and Using, or neither
	ERR_MERGE_RECORD         // a directive that needs records
	ERR_MERGE_ON             // Using without On
	ERR_MERGE_SCOPE          // NotMatchedBySource for all of the rows without gosql.All
	ERR_MERGE_ALL            // gosql.All that isn't needed
	ERR_MERGE_UNNEST         // NotMatchedBySource with many records but without unnest
	ERR_MERGE_RETURN         // Return of one record with NotMatchedBySource
	ERR_LIST_RECORD          // the columns are listed but there's no record
	ERR_ERRORS_LITERAL       // the method Errors doesn't return a literal with constant names
	ERR_PLACEHOLDER          // "$" followed by a name or number
	ERR_RAW_CLAUSE           // a clause next to a "raw" tag
	ERR_RAW_NESTED           // a raw query nested somewhere else than in With
	ERR_RAW_FILE             // the file with the SQL can't be read
	ERR_RAW_EMPTY            // there's no SQL
	ERR_RAW_OPTION           // "coalesce", or an aggregate, can't be added to the SQL
	ERR_RAW_QUALIFIED        // a column of a relation in the record of a raw query
	ERR_RAW_ARG              // the tag of an argument is not a placeholder
	ERR_RAW_ARG_UNUSED       // the SQL has no such placeholder
	ERR_RAW_ARG_DUPLICATE    // two arguments with the same placeholder
	ERR_RAW_ARG_MISSING      // a placeholder without an argument
)

func (e ErrorCode) ident() string {
	return fmt.Sprintf("%T_%d", e, uint(e))
}

func init() {
	errors.ParseTemplate(error_template)
}

var error_template = `
{{ define "` + ERR_FIELD_UNKNOWN.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected field {{bad .Field.Label}}
{{- end }}

{{ define "` + ERR_REL_MISSING.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has no field with a {{good "rel"}} tag
{{- end }}

{{ define "` + ERR_REL_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is the second field with a "rel" tag
{{- end }}

{{ define "` + ERR_REL_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid rel tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected a table and an optional alias, e.g. "{{good "users u"}}")
{{- end }}

{{ define "` + ERR_REL_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: the type of {{.Field.Label}} can't be {{bad .Field.Type.String}}
	(an iterator has to be a "{{good "func(T) error"}}", or an interface with one such method)
{{- end }}

{{ define "` + ERR_REL_COLUMN.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid rel tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected a column with its table, e.g. "{{good "users.id"}}")
{{- end }}

{{ define "` + ERR_REL_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the type of {{bad .Field.Label}} has no fields with columns
{{- end }}

{{ define "` + ERR_TAG_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the tag "{{bad .Field.Tag}}" of {{.Field.Label}} has no column
{{- end }}

{{ define "` + ERR_TAG_COMMA.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected "," in the tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(options have to be separated from the column by "{{good ";"}}")
{{- end }}

{{ define "` + ERR_OPTION_UNKNOWN.ident() + `" -}}
{{pos .Field.FileAndLine}}: unknown option "{{bad .Value}}" in the tag of {{.Field.Label}}
{{- end }}

{{ define "` + ERR_COALESCE_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad "coalesce"}}" of {{.Field.Label}} needs a value, e.g. "{{good "coalesce(x)"}}"
	(there's no default one for the type {{.Field.Type}})
{{- end }}

{{ define "` + ERR_AGGREGATE_MISSING.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad .Value}}" of {{.Field.Label}} can be used only with an aggregate, e.g. "{{good ";count"}}"
	(the clauses of the query are Where and gosql.Distinct)
{{- end }}

{{ define "` + ERR_AGGREGATE_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} has a second aggregate, "{{bad .Value}}"
{{- end }}

{{ define "` + ERR_STRUCT_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has to be a struct with at least one field
{{- end }}

{{ define "` + ERR_TAG_MISSING.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has no sql tag
{{- end }}

{{ define "` + ERR_BOOL_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid bool tag "{{bad .Value}}" of {{.Field.Label}}
	(it can only be "{{good "or"}}", and not on the first condition)
{{- end }}

{{ define "` + ERR_GROUP_NAME.ident() + `" -}}
{{pos .Field.FileAndLine}}: the name of the group {{bad .Field.Label}} doesn't match how it's joined
	("Or" can't be the first condition, and "And" can't have the bool tag "or")
{{- end }}

{{ define "` + ERR_NO_VALUE.ident() + `" -}}
{{pos .Field.FileAndLine}}: there's no value for the "$" in the sql tag "{{bad .Field.Tag}}"
{{- end }}

{{ define "` + ERR_VALUE_COUNT.ident() + `" -}}
{{pos .Field.FileAndLine}}: the sql tag "{{bad .Field.Tag}}" of {{.Field.Label}} needs one "$" for each of the struct's fields
{{- end }}

{{ define "` + ERR_FIELD_UNEXPORTED.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is not exported by its package
{{- end }}

{{ define "` + ERR_NESTED_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} with the tag "{{.Field.Tag}}" can't be of type {{bad .Field.Type.String}}
	(expected a struct or a pointer to a struct)
{{- end }}

{{ define "` + ERR_NESTED_RECURSIVE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is nested in a struct of the same type
{{- end }}

{{ define "` + ERR_JOIN_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is not a join
	(expected one, e.g. {{good "gosql.LeftJoin"}}, a query with a join tag, or a struct that starts with one of them)
{{- end }}

{{ define "` + ERR_JOIN_FIELD.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected field {{bad .Field.Label}} in a join
	(the conditions have to be in {{good "On"}}, and a query needs a join tag, e.g. "{{good "left s"}}")
{{- end }}

{{ define "` + ERR_JOIN_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid join tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected inner, left, right, full, or cross, and the name of the query, e.g. "{{good "left s"}}")
{{- end }}

{{ define "` + ERR_CLAUSE_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is the second one of its kind
{{- end }}

{{ define "` + ERR_LIMIT_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} can't be of type {{bad .Field.Type.String}}
	(expected an integer or a pointer to one)
{{- end }}

{{ define "` + ERR_LIMIT_DEFAULT.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid default "{{bad .Field.Tag}}" of {{.Field.Label}}
	(it has to be a number, and the field can't be a pointer)
{{- end }}

{{ define "` + ERR_AGGREGATE_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} can't be of type {{bad .Field.Type.String}}
	(expected {{if eq .Field.Name "Count"}}an integer{{else}}a bool{{end}}, to select a column use another name)
{{- end }}

{{ define "` + ERR_CLAUSE_AGGREGATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used with {{.Value}}
{{- end }}

{{ define "` + ERR_WITH_NAME.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid sql tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected just a name, e.g. "{{good "stats"}}")
{{- end }}

{{ define "` + ERR_COLUMN_UNNAMED.ident() + `" -}}
{{pos .Field.FileAndLine}}: the expression "{{bad .Field.Tag}}" of {{.Field.Label}} needs a name
	(add one, e.g. "{{good "count(*) AS total"}}", so that the other queries can use it)
{{- end }}

{{ define "` + ERR_INTERSECT_ORDER.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't follow {{.Value}}, because INTERSECT is executed first
	(put it into {{good .Value}}, or before it)
{{- end }}

{{ define "` + ERR_REL_NO_COLUMNS.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has no columns, but this query needs a field that lists them
	(it's enough for Exists, and for a query that's joined or in With, unless it has a set operation)
{{- end }}

{{ define "` + ERR_SUBQUERY_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: the query {{bad .Field.Label}} needs a tag with an operator, e.g. "{{good "u.id IN"}}"
	(only queries named Exists or NotExists don't)
{{- end }}

{{ define "` + ERR_SUBQUERY_COUNT.ident() + `" -}}
{{pos .Field.FileAndLine}}: the sql tag "{{bad .Field.Tag}}" of the query {{.Field.Label}} has more than one "$"
{{- end }}

{{ define "` + ERR_JOIN_CONDITION.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} {{if eq .Value "CROSS JOIN"}}can't have{{else}}needs{{end}} a condition, it's a {{.Value}}
{{- end }}

{{ define "` + ERR_DISTINCT_TAG.ident() + `" -}}
{{pos .Field.FileAndLine}}: unexpected tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(for DISTINCT ON use {{good "gosql.DistinctOn"}})
{{- end }}

{{ define "` + ERR_LOCK_RELATION.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid sql tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected one table or alias with options, e.g. "{{good "p;skip locked"}}")
{{- end }}

{{ define "` + ERR_NULLEMPTY_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad "nullempty"}}" can't be used with {{.Field.Label}} of type {{.Field.Type}}
	(only with types that can be compared)
{{- end }}

{{ define "` + ERR_NESTED_KIND.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used here, a query that writes has to be in the outermost {{good "With"}}
{{- end }}

{{ define "` + ERR_WITH_UNNEST.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs the option {{good "unnest"}}
	(it's required for all of the slices if a query in With writes)
{{- end }}

{{ define "` + ERR_WITH_AFFECTED.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used in With, the number is known only for the main query
{{- end }}

{{ define "` + ERR_INSERT_CLAUSE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used together with Set, From or Where, they belong in it
{{- end }}

{{ define "` + ERR_SET_COLUMN.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected an assignment to a single column, e.g. "{{good "price = p.price"}}")
{{- end }}

{{ define "` + ERR_RETURN_FROM.ident() + `" -}}
{{pos .Field.FileAndLine}}: gosql.Return can't be used for many records together with From or Where
	(it's not known which row belongs to which record, use {{good "Result"}})
{{- end }}

{{ define "` + ERR_RETURN_ALL.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs a list of columns, "*" are those of a record
{{- end }}

{{ define "` + ERR_FILTER_RECORD.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} of type {{bad .Field.Type.String}} can't be used in a filter, it has to be a single record
{{- end }}

{{ define "` + ERR_FILTER_KEY.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad .Value}}", the name of {{.Field.Label}} in JSON, can't be used as a key in a filter
	(only letters, digits and "_" can, exclude the field with the option {{good "-f"}})
{{- end }}

{{ define "` + ERR_FILTER_KEY_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: the key "{{bad .Value}}" of {{.Field.Label}} is already used by another field
	(exclude one of them with the option {{good "-f"}})
{{- end }}

{{ define "` + ERR_FILTER_NESTED.ident() + `" -}}
{{pos .Field.FileAndLine}}: the filter {{bad .Field.Label}} can't be used here, only in the main query, and not in an INSERT or a MERGE
{{- end }}

{{ define "` + ERR_FILTER_REL.ident() + `" -}}
{{pos .Field.FileAndLine}}: the filter {{.Field.Label}} is for "{{bad .Value}}", the table and the alias of the query have to be the same
{{- end }}

{{ define "` + ERR_FILTER_CLAUSE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used together with the filter {{.Value}}
{{- end }}

{{ define "` + ERR_TOTAL.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can only be used if many rows are selected with a filter, and nothing is written in With
{{- end }}

{{ define "` + ERR_WRITE_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} of type {{bad .Field.Type.String}} can't be written
	(expected a record, a single value, or a slice of them)
{{- end }}

{{ define "` + ERR_INSERT_SELECT.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used here, a {{good "gosql.Relation"}} and a query named {{good "Select"}} need each other
{{- end }}

{{ define "` + ERR_UNNEST_ONE.ident() + `" -}}
{{pos .Field.FileAndLine}}: the option "{{bad "unnest"}}" of {{.Field.Label}} is only for slices
{{- end }}

{{ define "` + ERR_CONFLICT_ACTION.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs either {{good "gosql.DoNothing"}}, or an update
	(an update is {{good "gosql.Update"}}, or Set, or both, optionally with Where)
{{- end }}

{{ define "` + ERR_CONFLICT_TARGET.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs either {{good "gosql.Conflict"}}, optionally with gosql.ConflictWhere, or {{good "gosql.Constraint"}}
{{- end }}

{{ define "` + ERR_COLUMN_LIST.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad .Value}}" in the tag of {{.Field.Label}} is not a column
	(use Set for anything else)
{{- end }}

{{ define "` + ERR_RETURN_CONFLICT.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used, since OnConflict may skip some of the rows
	(without them it's not known which row belongs to which record, use {{good "Result"}})
{{- end }}

{{ define "` + ERR_RESULT_TARGET.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} has to be a single row if {{.Value}} is one, and otherwise a slice or an iterator
{{- end }}

{{ define "` + ERR_RETURN_RESULT.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used together with Result
	(the columns are those of Result)
{{- end }}

{{ define "` + ERR_RETURN_COLUMN.ident() + `" -}}
{{pos .Field.FileAndLine}}: the record has no field with the column "{{bad .Value}}" from the tag of {{.Field.Label}}
{{- end }}

{{ define "` + ERR_AFFECTED_TYPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} can't be of type {{bad .Field.Type.String}}, it has to be an integer
{{- end }}

{{ define "` + ERR_AFFECTED_RESULT.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used by a query that returns columns
{{- end }}

{{ define "` + ERR_KEY_LIST.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected the names of columns, e.g. "{{good "tenant_id, number"}}")
{{- end }}

{{ define "` + ERR_FROM_FIRST.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be the first item of {{.Value}}
	(it has to be a {{good "gosql.Relation"}}, a struct with one that's followed by Args, or a query)
{{- end }}

{{ define "` + ERR_ARGS_FUNC.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs a function, but the tag is "{{bad .Value}}"
	(expected the name followed by "()" and an optional alias, e.g. "{{good "org_stats() s"}}")
{{- end }}

{{ define "` + ERR_ARG_VALUE.ident() + `" -}}
{{pos .Field.FileAndLine}}: the value of {{.Field.Label}} is not used in its tag "{{bad .Field.Tag}}"
	(add a "$" in its place, or use {{good "gosql.Column"}} if there's no value)
{{- end }}

{{ define "` + ERR_CALL_FUNC.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid rel tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(expected a function or a procedure followed by "()", e.g. "{{good "check_access()"}}", its arguments belong in Args)
{{- end }}

{{ define "` + ERR_CALL_CLAUSE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used in a call, it can only have {{good "Args"}}
	(to use a function as a table, start the name of the type with "{{good "Select"}}")
{{- end }}

{{ define "` + ERR_CALL_NESTED.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is a call, it can't be used in another query
	(start the name of its type with "{{good "Select"}}")
{{- end }}

{{ define "` + ERR_MERGE_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the merge of {{bad .Field.Label}} does nothing
	(add {{good "Matched"}}, {{good "NotMatched"}}, or {{good "NotMatchedBySource"}})
{{- end }}

{{ define "` + ERR_MERGE_ACTION.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs exactly one of: {{good .Value}}
	(Set can be on its own, or together with Update or Insert)
{{- end }}

{{ define "` + ERR_MERGE_SOURCE.ident() + `" -}}
{{pos .Field.FileAndLine}}: the rows to be merged are either the records in {{bad .Field.Label}}, or those of Using
	(use {{good "gosql.Relation"}} together with Using, or a record without it)
{{- end }}

{{ define "` + ERR_MERGE_RECORD.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can be used only if records are merged
	(with Using use {{good "On"}} to match the rows, and {{good "Set"}} to write them)
{{- end }}

{{ define "` + ERR_MERGE_ON.ident() + `" -}}
{{pos .Field.FileAndLine}}: the merge of {{bad .Field.Label}} needs {{good "On"}}, with the conditions that match the rows
{{- end }}

{{ define "` + ERR_MERGE_SCOPE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} would affect all of the other rows in the table
	(limit it with {{good "Where"}}, or, if that's what it's meant for, add {{good "gosql.All"}})
{{- end }}

{{ define "` + ERR_MERGE_ALL.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is only for a NotMatchedBySource without Where
{{- end }}

{{ define "` + ERR_MERGE_UNNEST.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs the option {{good "unnest"}}
	(with {{.Value}} an empty slice is executed too, and that's not possible without it)
{{- end }}

{{ define "` + ERR_MERGE_RETURN.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used for a single record together with {{.Value}}
	(more rows can be returned, use {{good "Result"}})
{{- end }}

{{ define "` + ERR_LIST_RECORD.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} lists the columns of a record, and there's none
	(use {{good "Set"}} to write them)
{{- end }}

{{ define "` + ERR_ERRORS_LITERAL.ident() + `" -}}
{{pos .Field.FileAndLine}}: the method Errors of {{bad .Field.Label}} has to return a literal, with constants for the names
	(otherwise they can't be checked, use {{good "Other"}} for anything else)
{{- end }}

{{ define "` + ERR_PLACEHOLDER.ident() + `" -}}
{{pos .Field.FileAndLine}}: invalid placeholder in the sql tag "{{bad .Field.Tag}}" of {{.Field.Label}}
	(the value of the field is just "{{good "$"}}")
{{- end }}

{{ define "` + ERR_RAW_CLAUSE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} can't be used with a "raw" tag
	(put the raw query in {{good "With"}}, and the clause in the query that selects from it)
{{- end }}

{{ define "` + ERR_RAW_NESTED.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} is a raw query, it can be used in another query only in {{good "With"}}
{{- end }}

{{ define "` + ERR_RAW_FILE.ident() + `" -}}
{{pos .Field.FileAndLine}}: can't read the file "{{bad .Field.Tag}}" of {{.Field.Label}}: {{.Value}}
{{- end }}

{{ define "` + ERR_RAW_EMPTY.ident() + `" -}}
{{pos .Field.FileAndLine}}: the SQL of {{bad .Field.Label}} is empty
{{- end }}

{{ define "` + ERR_RAW_OPTION.ident() + `" -}}
{{pos .Field.FileAndLine}}: the option "{{bad .Value}}" of {{.Field.Label}} can't be used with a raw query
	(it has to be a part of the SQL)
{{- end }}

{{ define "` + ERR_RAW_QUALIFIED.ident() + `" -}}
{{pos .Field.FileAndLine}}: "{{bad .Value}}" of {{.Field.Label}} can't be matched with a column of the raw query
	(the columns are matched by their names alone, use e.g. "{{good "user_*"}}" in place of "u.*")
{{- end }}

{{ define "` + ERR_RAW_ARG.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{bad .Field.Label}} needs its placeholder in the sql tag, e.g. "{{good "$1"}}"
{{- end }}

{{ define "` + ERR_RAW_ARG_UNUSED.ident() + `" -}}
{{pos .Field.FileAndLine}}: the SQL doesn't use the placeholder "{{bad .Value}}" of {{.Field.Label}}
{{- end }}

{{ define "` + ERR_RAW_ARG_DUPLICATE.ident() + `" -}}
{{pos .Field.FileAndLine}}: {{.Field.Label}} is the second field with the placeholder "{{bad .Field.Tag}}"
{{- end }}

{{ define "` + ERR_RAW_ARG_MISSING.ident() + `" -}}
{{pos .Field.FileAndLine}}: the placeholder "{{bad .Value}}" in the SQL of {{.Field.Label}} has no field in {{good "Args"}}
{{- end }}

{{ define "` + ERR_AFTER_SCAN.ident() + `" -}}
{{pos .Field.FileAndLine}}: the method AfterScan of {{bad .Value}}, the type of {{.Field.Label}}, can't be called
	(it has to be "{{good "func (*"}}{{good .Value}}{{good ") AfterScan()"}}")
{{- end }}
`
