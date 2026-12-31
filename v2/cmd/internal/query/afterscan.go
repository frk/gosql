package query

import (
	"go/types"
	"slices"
	"strings"
)

// Record is a record that's read by the query, or one that's nested in it, whose
// method AfterScan has to be called, or that contains such a record.
type Record struct {
	*Field
	// Indicates whether the type itself has the method AfterScan.
	HasAfterScan bool
	// Indicates whether the field is a pointer that's nil if the row is missing.
	IsOptional bool
	// The records nested in the record.
	Nested []*Record
}

// afterScan sets the record of the query, if there's any AfterScan to be called.
func (a *analyzer) afterScan(q *Query) error {
	if !q.IsRecord || len(q.Columns) == 0 {
		return nil
	}
	root := *q.Dest
	root.Type = q.RowType
	record := &Record{Field: &root}
	for _, c := range q.Columns {
		a.addRecords(q, record, strings.TrimPrefix(c.Path, root.Path+"."))
	}
	needsCall, err := findAfterScan(record)
	if needsCall {
		q.Record = record
	}
	return err
}

// addRecords adds the records that lead to the column to those
// nested in r. The path is that of the column's field in r.
func (a *analyzer) addRecords(q *Query, r *Record, path string) {
	name, rest, isNested := strings.Cut(path, ".")
	if !isNested {
		return
	}
	st := recordType(r.Type).Underlying().(*types.Struct)
	i := 0
	for st.Field(i).Name() != name {
		i++
	}
	f := a.field(r.Path, st, i, "sql")

	isSame := func(n *Record) bool { return n.Path == f.Path }
	if !slices.ContainsFunc(r.Nested, isSame) {
		isOptional := func(n *Nested) bool { return n.Path == f.Path && n.IsOptional }
		r.Nested = append(r.Nested, &Record{
			Field:      f,
			IsOptional: slices.ContainsFunc(q.NestedPtrs, isOptional),
		})
	}
	a.addRecords(q, r.Nested[slices.IndexFunc(r.Nested, isSame)], rest)
}

// findAfterScan reports whether or not there's any AfterScan to be
// called. The nested records for which there's none are removed.
func findAfterScan(r *Record) (needsCall bool, err error) {
	var nested []*Record
	for _, n := range r.Nested {
		switch needsCall, err := findAfterScan(n); {
		case err != nil:
			return false, err
		case needsCall:
			nested = append(nested, n)
		}
	}
	r.Nested = nested

	// A method that's promoted from an embedded record is not among
	// these. It's called on that record, so it must not be called twice.
	named, ok := types.Unalias(recordType(r.Type)).(*types.Named)
	if !ok {
		return len(nested) > 0, nil
	}
	for m := range named.Methods() {
		if m.Name() != "AfterScan" {
			continue
		}
		sig := m.Signature()
		_, isPtr := types.Unalias(sig.Recv().Type()).(*types.Pointer)
		if !isPtr || sig.Params().Len() > 0 || sig.Results().Len() > 0 {
			return false, &Error{Code: ERR_AFTER_SCAN, Field: r.Field, Value: named.Obj().Name()}
		}
		r.HasAfterScan = true
	}
	return r.HasAfterScan || len(nested) > 0, nil
}
