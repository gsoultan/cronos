// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Runs statements against a database through cronos's own drivers, for live scripts.

//go:build ignore

package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/gsoultan/caduceus/clickhouse/stdlib"
	_ "github.com/gsoultan/caduceus/mssql/stdlib"
	_ "github.com/gsoultan/caduceus/mysql/stdlib"
	_ "github.com/gsoultan/caduceus/stdlib"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
)

// go run scripts/sqlexec.go <driver> <dsn> <statement>... runs each statement
// in order and stops at the first that fails. The driver is a datasource's
// (postgres, mysql, sqlserver, clickhouse), so no client tool is needed.
func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "usage: sqlexec <driver> <dsn> <statement>...")
		os.Exit(2)
	}
	db, err := sql.Open(registry.SQLDriver(os.Args[1]), os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close()
	for _, s := range os.Args[3:] {
		if _, err := db.Exec(s); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", s, err)
			os.Exit(1)
		}
	}
}
