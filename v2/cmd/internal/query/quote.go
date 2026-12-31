package query

import (
	"go/types"
	"regexp"
	"strings"
)

const rxPath = rxIdent + `(?:\.` + rxIdent + `)*`

var (
	rxOneIdent = regexp.MustCompile(rxIdent)
	// A name on its own, or at the start of a condition, of an assignment,
	// or of an item of ORDER BY. It's never the start of e.g. "NOT x".
	rxPlainName = regexp.MustCompile(`^` + rxPath + `(?:$|\s*[-=<>!~@&|?+*/%^#:\[]|` +
		`\s+(?i:IS|IN|NOT|LIKE|ILIKE|SIMILAR|BETWEEN|OVERLAPS|AT|COLLATE|ASC|DESC|NULLS)\b)`)
	// The columns of a nested struct, e.g. "u.*", "address_*", or "u.address_*".
	rxPlainStar = regexp.MustCompile(`^((?:` + rxIdent + `\.)*)(\w*\*)$`)
	// A table with an optional alias, and the condition of its join.
	rxPlainTable = regexp.MustCompile(`^(` + rxPath + `(?:\s+(?:(?i:AS)\s+)?` + rxIdent + `)?)` +
		`((?:\s+(?i:ON|USING)\b.*)?)$`)
	// These look like names but they aren't.
	rxNoName      = regexp.MustCompile(`^(?i:true|false|null|current_\w+|localtime(?:stamp)?|session_user)$`)
	rxNoTable     = regexp.MustCompile(`^(?i:ONLY|LATERAL)\s`)
	rxAsKeyword   = regexp.MustCompile(`\s(?i:AS)\s`)
	rxStartOfName = regexp.MustCompile(`^` + rxPath)
)

// quoteTag quotes the names in the tag of a field with the type t, except for
// those inside of expressions. The isRel says whether it's a "rel" tag.
func quoteTag(t types.Type, tag string, isRel bool) string {
	dir := directive(t)
	if dir == "Frame" { // e.g. ROWS BETWEEN
		return tag
	}
	end := len(tag)
	walk(tag, func(i, _ int) bool {
		if tag[i] == ';' {
			end = i
		}
		return end == len(tag)
	})
	sql, opts := strings.TrimSpace(tag[:end]), tag[end:]

	_, isJoin := joinKeywords[dir]
	if m := rxPlainTable.FindStringSubmatch(sql); m != nil &&
		(isRel || isJoin || dir == "Relation") && !rxNoTable.MatchString(sql) {
		return quoteTable(m[1]) + m[2] + opts
	}
	items := splitList(sql)
	for i, item := range items {
		items[i] = quoteItem(item)
	}
	return strings.Join(items, ", ") + opts
}

// quoteTable quotes the names of a table, or of its column, and of the alias.
func quoteTable(sql string) string {
	if loc := rxAsKeyword.FindStringIndex(sql); loc != nil {
		return quotePath(sql[:loc[0]]) + sql[loc[0]:loc[1]] + quotePath(sql[loc[1]:])
	}
	return quotePath(sql)
}

func quoteItem(item string) string {
	if m := rxPlainStar.FindStringSubmatch(item); m != nil {
		return quotePath(m[1]) + m[2]
	}
	if m := rxAlias.FindStringSubmatch(item); m != nil { // e.g. "count(*) AS total"
		return quoteItem(m[1]) + item[len(m[1]):len(item)-len(m[2])] + quotePath(m[2])
	}
	if !rxPlainName.MatchString(item) {
		return item
	}
	name := rxStartOfName.FindString(item)
	if rxNoName.MatchString(name) {
		return item
	}
	return quotePath(name) + item[len(name):]
}

// quotePath quotes all of the names in the SQL.
func quotePath(sql string) string {
	return rxOneIdent.ReplaceAllStringFunc(sql, func(name string) string {
		if strings.HasPrefix(name, `"`) {
			return name
		}
		return `"` + name + `"`
	})
}

// addPrefix returns the name of a nested struct's column. The prefix ends with
// a ".", or with the start of the name, which then belongs inside of the quotes.
func addPrefix(prefix, name string) string {
	start := prefix[strings.LastIndex(prefix, ".")+1:]
	if start == "" || !strings.HasPrefix(name, `"`) {
		return prefix + name
	}
	return strings.TrimSuffix(prefix, start) + `"` + start + name[1:]
}
