// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a statement translated to another database answers the same
// there as it did where it was written.

package sql_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/gsoultan/caduceus/clickhouse/stdlib"
	_ "github.com/gsoultan/caduceus/mssql/stdlib"
	_ "github.com/gsoultan/caduceus/mysql/stdlib"
	_ "github.com/gsoultan/caduceus/stdlib"
	_ "modernc.org/sqlite"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/core/translate"
)

/*
TestTranslationsAnswerTheSame writes one table into every database it can
reach, runs a corpus of statements in each one's own dialect, translates each
statement to every other database, and requires the same rows back.

That is the claim a move rests on, and the unit tests cannot make it: they
prove what text comes out, not that two databases agree on what it means. A
week that starts on Sunday in one and Monday in the other passes every string
comparison and fails here.

SQLite always runs. The others are each set by a DSN, and skipped without one:

	CRONOS_TRANSLATE_POSTGRES   postgres://postgres:pw@127.0.0.1:5432/postgres?sslmode=disable
	CRONOS_TRANSLATE_MYSQL      root:pw@tcp(127.0.0.1:3306)/shop?parseTime=true
	CRONOS_TRANSLATE_SQLSERVER  sqlserver://sa:pw@localhost:1433?database=master&encrypt=disable
	CRONOS_TRANSLATE_CLICKHOUSE clickhouse://default:pw@127.0.0.1:9000/default
*/
func TestTranslationsAnswerTheSame(t *testing.T) {
	dbs := openAll(t)
	if len(dbs) < 2 {
		t.Skip("set at least one CRONOS_TRANSLATE_* DSN — SQLite alone has nothing to compare with")
	}
	for from, cases := range corpus {
		src, ok := dbs[from]
		if !ok {
			continue
		}
		for _, q := range cases {
			want := rows(t, src, q, from)
			for to, dst := range dbs {
				if to == from {
					continue
				}
				t.Run(fmt.Sprintf("%s to %s: %.40s", from, to, oneLine(q)), func(t *testing.T) {
					tr, err := translate.Translate(q, from, to)
					if err != nil {
						t.Fatal(err)
					}
					got := rows(t, dst, tr.SQL, to)
					if strings.Join(got, "\n") != strings.Join(want, "\n") {
						t.Errorf("%s answered differently.\nsource:\n%s\ntranslated:\n%s\nwant %q\ngot  %q",
							to, q, tr.SQL, want, got)
					}
				})
			}
		}
	}
}

// corpus is what authors write, in each database's own words.
var corpus = map[translate.Database][]string{
	translate.Postgres: {
		`SELECT date_trunc('month', placed) AS m, SUM(amount) AS total FROM public.translate_orders GROUP BY date_trunc('month', placed) ORDER BY 1`,
		`SELECT date_trunc('week', placed) AS w, COUNT(*) AS n FROM translate_orders GROUP BY 1 ORDER BY 1`,
		`SELECT date_trunc('quarter', placed) AS q, COUNT(*) AS n FROM translate_orders GROUP BY 1 ORDER BY 1`,
		`SELECT EXTRACT(YEAR FROM placed) AS y, EXTRACT(QUARTER FROM placed) AS q, EXTRACT(MONTH FROM placed) AS mo FROM translate_orders ORDER BY id`,
		`SELECT COUNT(*) AS n FROM translate_orders WHERE region ILIKE 'nor%'`,
		`SELECT id, id::text || '-' || region AS label, char_length(rep) AS len FROM translate_orders WHERE paid = TRUE ORDER BY id LIMIT 3 OFFSET 1`,
		`SELECT id FROM translate_orders WHERE placed >= DATE '2026-04-01' - INTERVAL '1 month' AND placed < TIMESTAMP '2026-05-01 00:00:00' ORDER BY id`,
		`SELECT COALESCE(note, 'none') AS note, strpos(rep, 'a') AS p FROM translate_orders ORDER BY id`,
		`SELECT id, region || ':' || rep AS who, amount::int AS whole, (amount * 2)::numeric(10,1) AS twice FROM translate_orders ORDER BY id`,
		`SELECT date_trunc('hour', placed) AS h, date_trunc('year', placed) AS y FROM translate_orders ORDER BY id`,
		`SELECT id, placed + INTERVAL '2 months' AS later, placed - INTERVAL '3 days' AS earlier FROM translate_orders ORDER BY id`,
		`SELECT rep, COUNT(*) AS n FROM translate_orders GROUP BY rep HAVING COUNT(*) > 2 ORDER BY 1`,
	},
	translate.SQLServer: {
		`SELECT TOP 4 [id], ISNULL(note, N'none') AS note, IIF(amount > 100, 'big', 'small') AS size FROM dbo.translate_orders WITH (NOLOCK) ORDER BY id`,
		`SELECT DATEADD(month, DATEDIFF(month, 0, placed), 0) AS m, SUM(amount) AS total FROM translate_orders GROUP BY DATEADD(month, DATEDIFF(month, 0, placed), 0) ORDER BY 1`,
		`SELECT id, DATEPART(quarter, placed) AS q, YEAR(placed) AS y, LEN(rep) AS l, CHARINDEX('a', rep) AS p FROM translate_orders ORDER BY id`,
		`SELECT id, DATEDIFF(day, placed, '2026-07-01') AS age FROM translate_orders ORDER BY id`,
		`SELECT id FROM translate_orders WHERE placed >= DATEADD(day, -30, '2026-06-20') ORDER BY id`,
	},
	translate.MySQL: {
		"SELECT DATE_FORMAT(placed, '%Y-%m-01') AS m, SUM(amount) AS total FROM translate_orders GROUP BY m ORDER BY m",
		"SELECT `id`, IFNULL(note, \"none\") AS note, IF(amount > 100, 'big', 'small') AS size FROM translate_orders ORDER BY id LIMIT 2, 3",
		"SELECT id, DATEDIFF('2026-07-01', placed) AS age, LOCATE('a', rep) AS p, YEAR(placed) AS y FROM translate_orders ORDER BY id",
		"SELECT id FROM translate_orders WHERE placed >= DATE_SUB('2026-06-20', INTERVAL 30 DAY) ORDER BY id",
		"SELECT COUNT(*) AS n FROM translate_orders WHERE region LIKE 'NOR%'",
	},
	translate.ClickHouse: {
		`SELECT toStartOfMonth(placed) AS m, sum(amount) AS total FROM translate_orders FINAL GROUP BY m ORDER BY m`,
		`SELECT toMonday(placed) AS w, count() AS n FROM translate_orders GROUP BY w ORDER BY w`,
		`SELECT uniqExact(rep) AS reps, countIf(amount > 100) AS big, sumIf(amount, amount > 100) AS big_total FROM translate_orders`,
		`SELECT id, toYear(placed) AS y, toDate(addDays(placed, 7)) AS later FROM translate_orders ORDER BY id LIMIT 5`,
	},
	translate.SQLite: {
		`SELECT strftime('%Y-%m-01', placed) AS m, SUM(amount) AS total FROM translate_orders GROUP BY 1 ORDER BY 1`,
		`SELECT date(placed, 'start of year') AS y, COUNT(*) AS n FROM translate_orders GROUP BY 1`,
		`SELECT id, length(rep) AS l, substr(rep, 1, 2) AS s, instr(rep, 'a') AS p FROM translate_orders ORDER BY id LIMIT 4`,
	},
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// seed is twelve orders across six months. The fourth of January 2026 is a
// Sunday, so a week that starts on the wrong day puts it in the wrong bucket.
var seed = [][]string{
	{"1", "2026-01-04 10:00:00", "North", "Ana", "120.50", "1", "'rush'"},
	{"2", "2026-01-05 09:30:00", "North East", "Budi", "80.00", "1", "NULL"},
	{"3", "2026-01-20 14:00:00", "South", "Citra", "200.00", "0", "NULL"},
	{"4", "2026-02-11 08:15:00", "north", "Ana", "55.25", "1", "'gift'"},
	{"5", "2026-02-28 23:00:00", "South", "Dewi", "310.00", "1", "NULL"},
	{"6", "2026-03-01 00:00:00", "West", "Eko", "99.99", "0", "NULL"},
	{"7", "2026-03-15 12:00:00", "North", "Budi", "150.00", "1", "NULL"},
	{"8", "2026-04-02 16:45:00", "South", "Citra", "45.00", "1", "'late'"},
	{"9", "2026-04-30 18:00:00", "West", "Ana", "500.00", "0", "NULL"},
	{"10", "2026-05-10 07:00:00", "North East", "Dewi", "75.75", "1", "NULL"},
	{"11", "2026-05-31 21:30:00", "South", "Eko", "130.00", "1", "NULL"},
	{"12", "2026-06-20 11:11:00", "North", "Budi", "60.00", "0", "NULL"},
}

var schema = map[translate.Database]string{
	translate.Postgres:   "CREATE TABLE translate_orders (id int PRIMARY KEY, placed timestamp, region text, rep text, amount numeric(12,2), paid boolean, note text)",
	translate.MySQL:      "CREATE TABLE translate_orders (id int PRIMARY KEY, placed datetime, region varchar(40), rep varchar(40), amount decimal(12,2), paid tinyint, note varchar(40))",
	translate.SQLServer:  "CREATE TABLE translate_orders (id int PRIMARY KEY, placed datetime2, region nvarchar(40), rep nvarchar(40), amount decimal(12,2), paid bit, note nvarchar(40))",
	translate.ClickHouse: "CREATE TABLE translate_orders (id Int32, placed DateTime, region String, rep String, amount Decimal(12,2), paid UInt8, note Nullable(String)) ENGINE = ReplacingMergeTree ORDER BY id",
	translate.SQLite:     "CREATE TABLE translate_orders (id integer PRIMARY KEY, placed text, region text, rep text, amount real, paid integer, note text)",
}

func openAll(t *testing.T) map[translate.Database]*sql.DB {
	t.Helper()
	dsns := map[translate.Database]string{
		translate.Postgres:   os.Getenv("CRONOS_TRANSLATE_POSTGRES"),
		translate.MySQL:      os.Getenv("CRONOS_TRANSLATE_MYSQL"),
		translate.SQLServer:  os.Getenv("CRONOS_TRANSLATE_SQLSERVER"),
		translate.ClickHouse: os.Getenv("CRONOS_TRANSLATE_CLICKHOUSE"),
		translate.SQLite:     "file:translate?mode=memory&cache=shared",
	}
	out := map[translate.Database]*sql.DB{}
	for d, dsn := range dsns {
		if dsn == "" {
			continue
		}
		db, err := sql.Open(registry.SQLDriver(string(d)), dsn)
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		t.Cleanup(func() { db.Close() })
		db.SetMaxOpenConns(1)
		load(t, db, d)
		out[d] = db
	}
	return out
}

func load(t *testing.T, db *sql.DB, d translate.Database) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = db.ExecContext(ctx, "DROP TABLE IF EXISTS translate_orders")
	if _, err := db.ExecContext(ctx, schema[d]); err != nil {
		t.Fatalf("%s: %v", d, err)
	}
	for _, r := range seed {
		paid := r[5]
		if d == translate.Postgres {
			paid = map[string]string{"1": "true", "0": "false"}[paid]
		}
		stmt := fmt.Sprintf("INSERT INTO translate_orders VALUES (%s, '%s', '%s', '%s', %s, %s, %s)",
			r[0], r[1], r[2], r[3], r[4], paid, r[6])
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", d, err)
		}
	}
}

// rows runs q and writes each row as one comparable line.
func rows(t *testing.T, db *sql.DB, q string, d translate.Database) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rs, err := db.QueryContext(ctx, q)
	if err != nil {
		t.Fatalf("%s refused:\n%s\n%v", d, q, err)
	}
	defer rs.Close()
	cols, _ := rs.Columns()
	var out []string
	for rs.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rs.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		cells := make([]string, len(vals))
		for i, v := range vals {
			cells[i] = norm(v)
		}
		out = append(out, strings.Join(cells, " | "))
	}
	if err := rs.Err(); err != nil {
		t.Fatalf("%s: %v", d, err)
	}
	if !strings.Contains(strings.ToUpper(q), "ORDER BY") {
		sort.Strings(out)
	}
	return out
}

var dateTime = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:[ T](\d{2}:\d{2}:\d{2}))?`)

// norm writes a value the way every database's driver can agree on: numbers
// to two places, dates without a midnight, booleans as 0 and 1.
func norm(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		return norm(string(x))
	case time.Time:
		return norm(x.UTC().Format("2006-01-02 15:04:05"))
	case bool:
		return map[bool]string{true: "1", false: "0"}[x]
	case string:
		if m := dateTime.FindStringSubmatch(x); m != nil {
			if m[2] == "" || m[2] == "00:00:00" {
				return m[1]
			}
			return m[1] + " " + m[2]
		}
		if f, err := strconv.ParseFloat(x, 64); err == nil {
			return strconv.FormatFloat(f, 'f', 2, 64)
		}
		return x
	}
	return norm(fmt.Sprint(v))
}
