package query

import (
	"regexp"
	"strings"
)

var (
	rxDollarQuote = regexp.MustCompile(`^\$(?:[A-Za-z_]\w*)?\$`)
	rxWord        = regexp.MustCompile(`^\w+`)
	// What precedes a string with escapes, unlike e.g. LIKE'\'.
	rxEscapes = regexp.MustCompile(`(?:^|\W)[eE]$`)
)

// splitTag splits the tag of a record's field into its SQL and its options.
func splitTag(f *Field) (sql string, opts []string, err error) {
	sql, rest := f.Tag, ""
	walk(f.Tag, func(i, depth int) bool {
		switch {
		case f.Tag[i] == ';':
			sql, rest = strings.TrimSpace(f.Tag[:i]), f.Tag[i+1:]
			return false
		case f.Tag[i] == ',' && depth == 0:
			err = &Error{Code: ERR_TAG_COMMA, Field: f}
			return false
		}
		return true
	})
	if err != nil {
		return "", nil, err
	}
	if sql == "" {
		return "", nil, &Error{Code: ERR_TAG_EMPTY, Field: f}
	}

	// the commas inside of parentheses, i.e.
	// those of coalesce's argument, don't separate options
	start := 0
	add := func(end int) {
		if opt := strings.TrimSpace(rest[start:end]); opt != "" {
			opts = append(opts, opt)
		}
		start = end + 1
	}
	walk(rest, func(i, depth int) bool {
		if rest[i] == ',' && depth == 0 {
			add(i)
		}
		return true
	})
	add(len(rest))
	return sql, opts, nil
}

// splitValues splits the field's tag by the "$" placeholders.
func splitValues(f *Field) (parts []string, err error) {
	start := 0
	walk(f.Tag, func(i, _ int) bool {
		if f.Tag[i] != '$' {
			return true
		}
		if rxWord.MatchString(f.Tag[i+1:]) { // e.g. "$1"
			err = &Error{Code: ERR_PLACEHOLDER, Field: f}
			return false
		}
		parts = append(parts, f.Tag[start:i])
		start = i + 1
		return true
	})
	return append(parts, f.Tag[start:]), err
}

// hasOr reports whether or not the
// condition has an OR that isn't in parentheses.
func hasOr(sql string) (ok bool) {
	word := 0 // the end of the last word
	walk(sql, func(i, depth int) bool {
		if i >= word {
			w := rxWord.FindString(sql[i:])
			word = i + len(w)
			ok = depth == 0 && strings.EqualFold(w, "or")
		}
		return !ok
	})
	return ok
}

// walk calls fn with the index of each byte of the SQL that's not in a quoted
// string or identifier, and with the number of the parentheses, or brackets,
// that are open at that point. It stops when fn returns false.
func walk(sql string, fn func(i, depth int) bool) {
	depth := 0
	for i := 0; i < len(sql); {
		if end := quotedEnd(sql, i); end > i {
			i = end
			continue
		}
		switch sql[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		}
		if !fn(i, depth) {
			return
		}
		i++
	}
}

// quotedEnd returns the index after the quoted string, or
// identifier, that starts at i, or i if there's none.
func quotedEnd(sql string, i int) int {
	switch c := sql[i]; c {
	case '$':
		if q := rxDollarQuote.FindString(sql[i:]); q != "" {
			start := i + len(q)
			if n := strings.Index(sql[start:], q); n > -1 {
				return start + n + len(q)
			}
			return len(sql)
		}
	case '\'', '"':
		// NOTE: a doubled quote is seen as the end of one
		// string and the start of another, the result is the same.
		hasEscapes := c == '\'' && rxEscapes.MatchString(sql[:i])
		for i++; i < len(sql); i++ {
			switch {
			case sql[i] == '\\' && hasEscapes:
				i++
			case sql[i] == c:
				return i + 1
			}
		}
		return len(sql)
	}
	return i
}
