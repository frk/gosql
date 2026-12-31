package query

import (
	"go/types"
	"testing"
)

func Test_quoteTag(t *testing.T) {
	tests := []struct{ tag, want string }{
		{`createdAt`, `"createdAt"`},
		{`"createdAt"`, `"createdAt"`},
		{`u.order;coalesce(x, y),-w`, `"u"."order";coalesce(x, y),-w`},
		{`address_*`, `address_*`},
		{`u.*`, `"u".*`},
		{`u.address_*`, `"u".address_*`},
		{`*, id`, `*, "id"`},
		{`createdAt DESC NULLS LAST, id`, `"createdAt" DESC NULLS LAST, "id"`},
		{`createdAt >=`, `"createdAt" >=`},
		{`views = views + $`, `"views" = views + $`},
		{`p.name IS NOT NULL`, `"p"."name" IS NOT NULL`},
		{`tags[1]`, `"tags"[1]`},
		{`date::text`, `"date"::text`},
		{`_from => $::date`, `"_from" => $::date`},
		{`count(*) AS total`, `count(*) AS "total"`},
		{`u.name AS author`, `"u"."name" AS "author"`},
		{`CAST(x AS text)`, `CAST(x AS text)`},
		{`now()`, `now()`},
		{`lower(email) =`, `lower(email) =`},
		{`NOT done`, `NOT done`},
		{`CASE WHEN a THEN b END`, `CASE WHEN a THEN b END`},
		{`true`, `true`},
		{`current_date - $::int`, `current_date - $::int`},
		{`'a;b'`, `'a;b'`},
		{`10`, `10`},
		{``, ``},
	}
	for _, tt := range tests {
		if got := quoteTag(types.Typ[types.Int], tt.tag, false); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.tag, got, tt.want)
		}
	}

	for _, tt := range []struct{ tag, want string }{
		{`users`, `"users"`},
		{`app.User u;unnest`, `"app"."User" "u";unnest`},
		{`users AS u`, `"users" AS "u"`},
		{`users.id u`, `"users"."id" "u"`},
		{`posts p ON p.userId = u.id`, `"posts" "p" ON p.userId = u.id`},
		{`active USING (id, b)`, `"active" USING (id, b)`},
		{`fn() f`, `fn() f`},
		{`ONLY users`, `ONLY users`},
		{`LATERAL (SELECT 1) x ON true`, `LATERAL (SELECT 1) x ON true`},
	} {
		if got := quoteTag(types.Typ[types.Int], tt.tag, true); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.tag, got, tt.want)
		}
	}
}

func Test_addPrefix(t *testing.T) {
	for _, tt := range [][3]string{
		{`u.`, `id`, `u.id`},
		{`"u".`, `"id"`, `"u"."id"`},
		{`"u".address_`, `"id"`, `"u"."address_id"`},
		{`address_`, `"id"`, `"address_id"`},
		{``, `"id"`, `"id"`},
	} {
		if got := addPrefix(tt[0], tt[1]); got != tt[2] {
			t.Errorf("%q: got %q", tt, got)
		}
	}
}
