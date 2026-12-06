// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Writing a statement's arguments in as literals, for SQL Server's showplan.

package explain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

/*
inlineSQLServer writes each @pN as the literal it was bound to.

Under SHOWPLAN_XML a statement sent as a remote procedure call, which is how a
parameterized query travels, comes back with no plan at all; only a plain
batch is planned. So the batch carries its values. Nothing in it runs — that
is what the setting means — and every value is quoted the way the server reads
it, a string as N'…' with its quotes doubled, so a value cannot become syntax.
The highest number is replaced first, so @p1 is never found inside @p10.
*/
func inlineSQLServer(statement string, args []any) (string, error) {
	for i := len(args); i >= 1; i-- {
		lit, err := sqlserverLiteral(args[i-1])
		if err != nil {
			return "", fmt.Errorf("argument @p%d: %w", i, err)
		}
		statement = strings.ReplaceAll(statement, "@p"+strconv.Itoa(i), lit)
	}
	return statement, nil
}

func sqlserverLiteral(v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "NULL", nil
	case string:
		return "N'" + strings.ReplaceAll(x, "'", "''") + "'", nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", x), nil
	case float32, float64:
		return strconv.FormatFloat(toFloat(x), 'g', -1, 64), nil
	case time.Time:
		return "'" + x.UTC().Format("2006-01-02T15:04:05.9999999") + "'", nil
	case []byte:
		return fmt.Sprintf("0x%X", x), nil
	}
	return "", fmt.Errorf("cannot write a %T as a literal", v)
}

func toFloat(v any) float64 {
	if f, ok := v.(float32); ok {
		return float64(f)
	}
	return v.(float64)
}
