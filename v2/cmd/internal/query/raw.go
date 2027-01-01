package query

import (
	"errors"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Raw is a query that's written as SQL, not as a struct.
type Raw struct {
	// The field with the "raw" tag, the SQL split by
	// its placeholders, and the fields with their values.
	*Cond
	// The fields of Args, ordered by the numbers of their placeholders.
	Args []*Field
	// The path of the file with the SQL, or an
	// empty string if the SQL is in the tag.
	File string
	// The line on which the SQL starts in the file.
	Line int
}

var (
	rxRaw         = regexp.MustCompile(`^[Rr]aw(?:[A-Z0-9_]|$)`)
	rxPlaceholder = regexp.MustCompile(`^\$[1-9]\d*`)
	rxRawArg      = regexp.MustCompile(`^\$[1-9]\d*$`)
	// The "$" in a name doesn't start a placeholder.
	rxRawWord = regexp.MustCompile(`^[A-Za-z_\x{80}-\x{10FFFF}][\w$\x{80}-\x{10FFFF}]*`)
)

// IsRaw reports whether or not the name is that of a raw
// query whose statement is none of the other kinds.
func IsRaw(name string) bool {
	return rxRaw.MatchString(name)
}

// IsQuery reports whether or not the type is a query
// struct, i.e. whether it has a field that says what is queried.
func IsQuery(named *types.Named) bool {
	st, ok := named.Underlying().(*types.Struct)
	return ok && isQueryStruct(st)
}

// isQueryStruct reports whether or not st is a query struct.
func isQueryStruct(st *types.Struct) bool {
	return hasTag(st, "rel") || hasTag(st, "raw")
}

// raw analyzes the fields of a query struct with a "raw" tag.
func (a *analyzer) raw(path string, st *types.Struct) (*Query, error) {
	if !a.isNested && IsRaw(a.q.Name) {
		a.q.Kind = RAW
	}
	var args *Field
	for i := range st.NumFields() {
		f := a.field(path, st, i, "raw")
		switch {
		case f.Tag != "" && a.q.IsCall:
			return nil, &Error{Code: ERR_CALL_CLAUSE, Field: f}
		case f.Tag != "" && a.q.Rel != nil:
			return nil, &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
		case f.Tag != "":
			a.q.Rel = f
			a.q.Dest = f
		case f.Name() == "Args":
			args = f
		case !a.isNested && errorMap(f) != nil:
			if a.q.ErrorMap != nil {
				return nil, &Error{Code: ERR_CLAUSE_DUPLICATE, Field: f}
			}
			a.q.ErrorMap = errorMap(f)
		case f.Name() == "RowsAffected":
			if err := a.rowsAffected(f); err != nil {
				return nil, err
			}
		default:
			return nil, &Error{Code: ERR_RAW_CLAUSE, Field: f}
		}
	}
	if err := a.rawResult(); err != nil {
		return nil, err
	}
	if a.q.RowsAffected != nil && len(a.q.Columns) > 0 {
		return nil, &Error{Code: ERR_AFFECTED_RESULT, Field: a.q.RowsAffected}
	}
	return a.q, a.rawSQL(args)
}

// rawResult analyzes the type of the field with the "raw" tag. The order
// of the columns is that of the fields until the query is checked.
func (a *analyzer) rawResult() error {
	rel := a.q.Rel
	if directive(rel.Type) == "Relation" {
		return nil
	}
	if err := a.target(); err != nil {
		return err
	}
	typ := recordType(a.q.RowType)
	if typ == nil {
		f := *rel
		f.Type = a.q.RowType
		a.q.Columns = []*Column{{Field: &f}}
		return nil
	}

	a.q.IsRecord = true
	if err := a.fields(rel.Path, typ, "", nil, nil); err != nil {
		return err
	}
	if len(a.q.Columns) == 0 {
		return &Error{Code: ERR_REL_EMPTY, Field: rel}
	}
	for _, c := range a.q.Columns {
		c.Relation = ""
		switch {
		case c.IsCoalesced:
			return &Error{Code: ERR_RAW_OPTION, Field: c.Field, Value: "coalesce"}
		case c.Aggregate != "":
			return &Error{Code: ERR_RAW_OPTION, Field: c.Field, Value: strings.ToLower(c.Aggregate)}
		case c.Name == "":
			return &Error{Code: ERR_COLUMN_UNNAMED, Field: c.Field}
		case c.Name == c.Ident && c.Expr != c.Ident:
			return &Error{Code: ERR_RAW_QUALIFIED, Field: c.Field, Value: c.Expr}
		}
	}
	return nil
}

// rawSQL reads the SQL and matches its placeholders with the
// fields of Args. The args can be nil if there are none.
func (a *analyzer) rawSQL(args *Field) error {
	rel := a.q.Rel
	raw := &Raw{Cond: &Cond{Field: rel}}
	a.q.Raw = raw

	sql := rel.Tag
	if strings.HasSuffix(sql, ".sql") {
		raw.File = filepath.Join(filepath.Dir(rel.Pos.Filename), sql)
		data, err := os.ReadFile(raw.File)
		if err != nil {
			return &Error{Code: ERR_RAW_FILE, Field: rel, Value: errors.Unwrap(err).Error()}
		}
		// a raw string literal can't have carriage returns
		sql = strings.ReplaceAll(string(data), "\r\n", "\n")
	}
	trimmed := strings.TrimSpace(sql)
	raw.Line = 1 + strings.Count(sql[:strings.Index(sql, trimmed)], "\n")

	parts, placeholders := splitRaw(trimmed)
	if parts[0] == "" && len(parts) == 1 {
		return &Error{Code: ERR_RAW_EMPTY, Field: rel}
	}
	raw.Parts = parts

	fields, err := a.rawArgs(args, placeholders)
	if err != nil {
		return err
	}
	for _, n := range placeholders {
		if fields[n] == nil {
			return &Error{Code: ERR_RAW_ARG_MISSING, Field: rel, Value: "$" + strconv.Itoa(n)}
		}
		raw.Values = append(raw.Values, fields[n])
	}
	slices.Sort(placeholders)
	for _, n := range slices.Compact(placeholders) {
		raw.Args = append(raw.Args, fields[n])
	}
	return nil
}

// rawArgs returns the fields of Args by the numbers of their placeholders.
func (a *analyzer) rawArgs(args *Field, placeholders []int) (map[int]*Field, error) {
	fields := make(map[int]*Field)
	if args == nil {
		return fields, nil
	}
	st := structOfFields(args.Type)
	if st == nil || st.NumFields() == 0 {
		return nil, &Error{Code: ERR_STRUCT_TYPE, Field: args}
	}
	for i := range st.NumFields() {
		f := a.field(args.Path, st, i, "sql")
		tag := f.Tag
		if tag == "" && st.NumFields() == 1 {
			tag = "$1"
		}
		if !rxRawArg.MatchString(tag) || directive(f.Type) != "" {
			return nil, &Error{Code: ERR_RAW_ARG, Field: f}
		}
		n, err := strconv.Atoi(tag[1:])
		if err != nil || !slices.Contains(placeholders, n) {
			return nil, &Error{Code: ERR_RAW_ARG_UNUSED, Field: f, Value: tag}
		}
		if fields[n] != nil {
			return nil, &Error{Code: ERR_RAW_ARG_DUPLICATE, Field: f}
		}
		fields[n] = f
	}
	return fields, nil
}

// splitRaw splits the SQL by its placeholders, and returns also their numbers.
// The semicolon at the end is left out, together with the comments around it, so
// that the SQL can be used inside of another query.
func splitRaw(sql string) (parts []string, placeholders []int) {
	start, end := 0, 0
	for i := 0; i < len(sql); {
		switch {
		case strings.HasPrefix(sql[i:], "--"), strings.HasPrefix(sql[i:], "/*"):
			i = commentEnd(sql, i)
			continue
		case strings.IndexByte(" \t\n\r\f\v;", sql[i]) > -1:
			i++
			continue
		}

		if m := rxPlaceholder.FindString(sql[i:]); m != "" {
			// a number that's too big has no field
			n, _ := strconv.Atoi(m[1:])
			parts = append(parts, sql[start:i])
			placeholders = append(placeholders, n)
			i += len(m)
			start = i
		} else if m := rxRawWord.FindString(sql[i:]); m != "" {
			i += len(m)
		} else if j := quotedEnd(sql, i); j > i {
			i = j
		} else {
			i++
		}
		end = i
	}
	return append(parts, sql[start:end]), placeholders
}

// commentEnd returns the index after the comment that starts at i.
func commentEnd(sql string, i int) int {
	if sql[i] == '-' {
		if n := strings.IndexByte(sql[i:], '\n'); n > -1 {
			return i + n
		}
		return len(sql)
	}
	depth := 0 // these can be nested
	for i < len(sql) {
		switch {
		case strings.HasPrefix(sql[i:], "/*"):
			depth++
			i += 2
		case strings.HasPrefix(sql[i:], "*/"):
			depth--
			i += 2
		default:
			i++
		}
		if depth == 0 {
			return i
		}
	}
	return i
}
