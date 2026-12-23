package sqlbuilder

import (
	"database/sql"
	"fmt"
	"testing"
)

func TestZZMatrix(t *testing.T) {
	fl := []Flavor{MySQL, PostgreSQL, SQLite, SQLServer, CQL, ClickHouse, Presto, Oracle, Informix, Doris}
	shared := NewWhereClause()
	wcs := []struct {
		n string
		f func() *WhereClause
	}{
		{"none", func() *WhereClause { return nil }},
		{"empty", func() *WhereClause { return NewWhereClause() }},
		{"sharedEmpty", func() *WhereClause { return shared }},
		{"copyEmpty", func() *WhereClause { return CopyWhereClause(shared) }},
		{"full", func() *WhereClause { c := NewCond(); return NewWhereClause().AddWhereExpr(c.Args, c.Equal("w", "W")) }},
		{"addNil", nil},
	}
	for _, f := range fl {
		for _, w := range wcs {
			sel := func() *SelectBuilder {
				s := f.NewSelectBuilder()
				s.Select("a").From("t").Join("j", s.Equal("j.k", "J"))
				if w.f == nil {
					s.AddWhereClause(nil)
				} else {
					s.WhereClause = w.f()
				}
				return s
			}
			full := func() *SelectBuilder {
				s := sel()
				s.GroupBy("a").Having(s.GreaterThan("c", "H")).OrderBy("a").Limit(5).Offset(6)
				return s
			}
			set := func(p **WhereClause) {
				if w.f == nil {
					*p = NewWhereClause()
				} else {
					*p = w.f()
				}
			}
			upd := func(tail bool) *UpdateBuilder {
				u := f.NewUpdateBuilder()
				u.Update("t")
				u.Set(u.Assign("s", "S"))
				set(&u.WhereClause)
				if tail {
					u.OrderBy("a").Limit(7).Returning("id")
				}
				return u
			}
			del := func(cte bool) *DeleteBuilder {
				d := f.NewDeleteBuilder()
				if cte {
					d.With(With(CTETable("old").As(Buildf("SELECT id FROM x WHERE age > %v", "C"))))
				}
				d.DeleteFrom("t")
				set(&d.WhereClause)
				d.Limit(8).Returning("id")
				return d
			}
			ctesel := f.NewSelectBuilder()
			ctesel.With(With(CTEQuery("q").As(full()))).Select("z").From("q").Where(ctesel.Equal("z", "Z"))
			outer := f.NewSelectBuilder()
			outer.Select("o").From(outer.BuilderAs(full(), "sub")).Where(outer.Equal("p", "P"), outer.In("i", full()), outer.Exists(sel()))
			named := f.NewUpdateBuilder()
			named.Update("t").Set(named.Assign("n", sql.Named("n", "N")), named.Assign("s", "S"))
			set(&named.WhereClause)
			named.SQL("/* " + named.Var("T") + " */")
			ins := f.NewInsertBuilder()
			ins.InsertInto("d").Cols("a").Select("a").From("t").WhereClause = nil
			cases := []struct {
				n string
				b Builder
			}{
				{"select", sel()}, {"selectFull", full()}, {"update", upd(false)}, {"updateTail", upd(true)},
				{"delete", del(false)}, {"deleteCTE", del(true)}, {"cteInner", ctesel},
				{"union", f.NewUnionBuilder().UnionAll(full(), sel()).Limit(9)}, {"nested", outer},
				{"build", Build("X $? Y $? Z $?", "1", sel(), "3")}, {"buildf", Buildf("X %v Y %v Z %v", "1", upd(true), "3")},
				{"named", named},
			}
			for _, c := range cases {
				q, a := c.b.BuildWithFlavor(f)
				q2, a2 := c.b.BuildWithFlavor(f)
				rep := "same"
				if q != q2 || fmt.Sprint(a) != fmt.Sprint(a2) {
					rep = "DIFF"
				}
				fmt.Printf("MX|%v|%s|%s|%s|%v|%s\n", f, c.n, w.n, q, a, rep)
			}
		}
	}
	// aliasing
	back := make([]interface{}, 1, 10)
	back[0] = "I"
	var nilwc *WhereClause
	q, a := nilwc.BuildWithFlavor(PostgreSQL, back...)
	fmt.Printf("AL|nil|%q|%v\n", q, a)
	_, r1 := NewWhereClause().BuildWithFlavor(PostgreSQL, back...)
	_, r2 := Buildf("x").BuildWithFlavor(PostgreSQL, back...)
	fmt.Printf("AL|empty/Buildf shares caller backing|%v|%v\n", len(r1) > 0 && &r1[0] == &back[0], &r2[0] == &back[0])
	_, n := NewWhereClause().Build()
	fmt.Printf("AL|Build nil|%v\n", n == nil)
	s := PostgreSQL.NewSelectBuilder()
	s.Select("a").From("t").Join("j", s.Equal("k", "J"))
	s.WhereClause = NewWhereClause()
	s.Having(s.Equal("h", "H"))
	_, x1 := s.BuildWithFlavor(PostgreSQL, back...)
	_, x2 := Buildf("%v %v %v", "p", "q", "r").BuildWithFlavor(PostgreSQL, back...)
	fmt.Printf("AL|two builds on one backing|%v|%v\n", x1, x2)
	_, y1 := s.Build()
	_, y2 := s.Build()
	_ = append(y1, "zz")
	y1[0] = "changed"
	fmt.Printf("AL|independent builds|%v\n", y2)
}
