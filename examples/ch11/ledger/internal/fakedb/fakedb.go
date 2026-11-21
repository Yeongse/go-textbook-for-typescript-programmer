// Package fakedb は、教材の検証用の小さなDBドライバ。
// 決まった形のSQLだけを解釈し、データをメモリ上に持つ。
package fakedb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrDuplicate は、主キー（最初の列）が重複したときのエラー。
var ErrDuplicate = errors.New("fakedb: duplicate key")

func init() { sql.Register("fakedb", drv{}) }

type row map[string]driver.Value

type store struct {
	txMu   sync.Mutex // トランザクションを1つずつ順に実行するための鍵
	mu     sync.Mutex
	tables map[string][]row
	pk     map[string]string
}

var stores sync.Map

type drv struct{}

func (drv) Open(name string) (driver.Conn, error) {
	s, _ := stores.LoadOrStore(name, &store{tables: map[string][]row{}, pk: map[string]string{}})
	return &conn{s: s.(*store)}, nil
}

type conn struct {
	s    *store
	inTx bool
	undo []func()
}

func (c *conn) Prepare(q string) (driver.Stmt, error) {
	return &stmt{c: c, q: strings.Join(strings.Fields(q), " ")}, nil
}
func (c *conn) Close() error { return nil }

func (c *conn) Begin() (driver.Tx, error) {
	c.s.txMu.Lock() // ほかのトランザクションが終わるまで待つ
	c.inTx, c.undo = true, nil
	return c, nil
}

func (c *conn) Commit() error {
	c.inTx, c.undo = false, nil
	c.s.txMu.Unlock()
	return nil
}

func (c *conn) Rollback() error {
	c.s.mu.Lock()
	for i := len(c.undo) - 1; i >= 0; i-- {
		c.undo[i]()
	}
	c.s.mu.Unlock()
	c.inTx, c.undo = false, nil
	c.s.txMu.Unlock()
	return nil
}

// トランザクションの外の文は、実行中のトランザクションが終わるのを待つ
func (c *conn) wait() func() {
	if c.inTx {
		return func() {}
	}
	c.s.txMu.Lock()
	return c.s.txMu.Unlock
}

func (c *conn) addUndo(f func()) {
	if c.inTx {
		c.undo = append(c.undo, f)
	}
}

type stmt struct {
	c *conn
	q string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return strings.Count(s.q, "?") }
func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.exec(args)
}
func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.query(context.Background(), args)
}
func (s *stmt) ExecContext(ctx context.Context, nv []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.exec(values(nv))
}
func (s *stmt) QueryContext(ctx context.Context, nv []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.query(ctx, values(nv))
}

func values(nv []driver.NamedValue) []driver.Value {
	out := make([]driver.Value, len(nv))
	for i, v := range nv {
		out[i] = v.Value
	}
	return out
}

var (
	reInsert    = regexp.MustCompile(`^INSERT INTO (\w+) \(([\w, ]+)\) VALUES \([?, ]+\)$`)
	reUpdateAdd = regexp.MustCompile(`^UPDATE (\w+) SET (\w+) = \w+ ([+-]) \? WHERE (\w+) = \?$`)
	reUpdateIf  = regexp.MustCompile(`^UPDATE (\w+) SET (\w+) = \w+ - \? WHERE (\w+) = \? AND (\w+) >= \?$`)
	reUpdateSet = regexp.MustCompile(`^UPDATE (\w+) SET (\w+) = \? WHERE (\w+) = \?$`)
	reSum       = regexp.MustCompile(`^SELECT COALESCE\(SUM\((\w+)\), 0\) FROM (\w+) WHERE (\w+) = \?$`)
	reSelect    = regexp.MustCompile(`^SELECT ([\w, ]+) FROM (\w+)(?: WHERE (\w+) = \?)?(?: ORDER BY (\w+))?$`)
)

func splitCols(s string) []string {
	cols := strings.Split(s, ",")
	for i := range cols {
		cols[i] = strings.TrimSpace(cols[i])
	}
	return cols
}

func (s *stmt) exec(args []driver.Value) (driver.Result, error) {
	defer s.c.wait()()
	st := s.c.s
	st.mu.Lock()
	defer st.mu.Unlock()

	if strings.HasPrefix(s.q, "CREATE TABLE") {
		return driver.RowsAffected(0), nil
	}
	if m := reInsert.FindStringSubmatch(s.q); m != nil {
		table, cols := m[1], splitCols(m[2])
		if _, ok := st.pk[table]; !ok {
			st.pk[table] = cols[0]
		}
		pk := st.pk[table]
		r := row{}
		for i, c := range cols {
			r[c] = args[i]
		}
		for _, old := range st.tables[table] {
			if old[pk] == r[pk] {
				return nil, fmt.Errorf("%w: %s.%s = %v", ErrDuplicate, table, pk, r[pk])
			}
		}
		st.tables[table] = append(st.tables[table], r)
		s.c.addUndo(func() {
			t := st.tables[table]
			for i := range t {
				if t[i][pk] == r[pk] {
					st.tables[table] = append(t[:i:i], t[i+1:]...)
					return
				}
			}
		})
		return driver.RowsAffected(1), nil
	}
	if m := reUpdateAdd.FindStringSubmatch(s.q); m != nil {
		table, col, sign, where := m[1], m[2], m[3], m[4]
		delta := args[0].(int64)
		if sign == "-" {
			delta = -delta
		}
		return s.update(table, col, where, args[1], func(old driver.Value) driver.Value {
			return old.(int64) + delta
		}), nil
	}
	if m := reUpdateIf.FindStringSubmatch(s.q); m != nil {
		table, col, where, cond := m[1], m[2], m[3], m[4]
		n := int64(0)
		for _, r := range st.tables[table] {
			if r[where] == args[1] && r[cond].(int64) >= args[2].(int64) {
				old := r[col]
				r[col] = old.(int64) - args[0].(int64)
				s.c.addUndo(func() { r[col] = old })
				n++
			}
		}
		return driver.RowsAffected(n), nil
	}
	if m := reUpdateSet.FindStringSubmatch(s.q); m != nil {
		return s.update(m[1], m[2], m[3], args[1], func(driver.Value) driver.Value {
			return args[0]
		}), nil
	}
	return nil, fmt.Errorf("fakedb: 解釈できないSQL: %s", s.q)
}

func (s *stmt) update(table, col, where string, key driver.Value, f func(driver.Value) driver.Value) driver.Result {
	n := int64(0)
	for _, r := range s.c.s.tables[table] {
		if r[where] == key {
			old := r[col]
			r[col] = f(old)
			s.c.addUndo(func() { r[col] = old })
			n++
		}
	}
	return driver.RowsAffected(n)
}

func (s *stmt) query(ctx context.Context, args []driver.Value) (driver.Rows, error) {
	if s.q == "SELECT sleep(?)" { // 指定したミリ秒だけ待つ。遅い問い合わせの代わり
		select {
		case <-time.After(time.Duration(args[0].(int64)) * time.Millisecond):
			return &rows{cols: []string{"sleep"}, data: [][]driver.Value{{int64(0)}}}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	defer s.c.wait()()
	st := s.c.s
	st.mu.Lock()
	defer st.mu.Unlock()

	if m := reSum.FindStringSubmatch(s.q); m != nil {
		col, table, where := m[1], m[2], m[3]
		sum := int64(0)
		for _, r := range st.tables[table] {
			if r[where] == args[0] {
				sum += r[col].(int64)
			}
		}
		return &rows{cols: []string{"sum"}, data: [][]driver.Value{{sum}}}, nil
	}
	if m := reSelect.FindStringSubmatch(s.q); m != nil {
		cols, table, where, order := splitCols(m[1]), m[2], m[3], m[4]
		var data [][]driver.Value
		for _, r := range st.tables[table] {
			if where != "" && r[where] != args[0] {
				continue
			}
			vals := make([]driver.Value, len(cols))
			for i, c := range cols {
				vals[i] = r[c]
			}
			data = append(data, vals)
		}
		for i, c := range cols {
			if c == order {
				sort.SliceStable(data, func(a, b int) bool { return less(data[a][i], data[b][i]) })
			}
		}
		return &rows{cols: cols, data: data}, nil
	}
	return nil, fmt.Errorf("fakedb: 解釈できないSQL: %s", s.q)
}

func less(a, b driver.Value) bool {
	switch x := a.(type) {
	case int64:
		return x < b.(int64)
	case string:
		return x < b.(string)
	}
	return false
}

type rows struct {
	cols []string
	data [][]driver.Value
	pos  int
}

func (r *rows) Columns() []string { return r.cols }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.pos >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.pos])
	r.pos++
	return nil
}
