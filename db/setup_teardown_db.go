/**
 * Copyright 2022 Comcast Cable Communications Management, LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * SPDX-License-Identifier: Apache-2.0
 */
package db

// Functions here are used to setup() and teardown() tables for unit test

import (
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	testSchemaMaxRetries = 3
)

// The production schema is the single source of truth for test tables.
//
//go:embed db_create_tables_xconf.cql
var xconfSchemaCql string

// Captures the table name and everything after it up to the terminating semicolon.
// Only statements at the start of a line match, so commented-out CREATE TABLE lines are skipped.
var createTableRe = regexp.MustCompile(`(?ism)^[ \t]*CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?("[^"]+"|\w+)\s*([^;]*);`)

type tableSchema struct {
	name string
	// body is the statement text after the table name, starting at the column list
	body string
}

func (t tableSchema) createStmt(keyspace string) string {
	return fmt.Sprintf(`CREATE TABLE IF NOT EXISTS "%s"."%s" %s`, keyspace, t.name, t.body)
}

// parseCreateTableStatements extracts CREATE TABLE statements from a CQL script and ignores everything else.
// Table names are returned without a keyspace so the caller decides where tables are created.
func parseCreateTableStatements(cql string) ([]tableSchema, error) {
	var tables []tableSchema
	for _, m := range createTableRe.FindAllStringSubmatch(cql, -1) {
		name := strings.Trim(m[1], `"`)
		if !strings.HasPrefix(m[1], `"`) {
			// unquoted CQL identifiers are case-insensitive and stored in lowercase
			name = strings.ToLower(name)
		}
		tables = append(tables, tableSchema{name: name, body: strings.TrimSpace(m[2])})
	}
	if len(tables) == 0 {
		return nil, errors.New("no CREATE TABLE statements found in schema")
	}
	return tables, nil
}

// xconfSchemaTables parses the embedded schema once; callers must not modify the returned slice.
var xconfSchemaTables = sync.OnceValues(func() ([]tableSchema, error) {
	return parseCreateTableStatements(xconfSchemaCql)
})

func (c *CassandraClient) SetUp() error {
	if !c.testOnly {
		err := errors.New("DB Setup() can only be invoked from unit test")
		fmt.Println(err.Error())
		return err
	}

	tables, err := xconfSchemaTables()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	c.ConcurrentQueries <- true
	defer func() { <-c.ConcurrentQueries }()

	for _, t := range tables {
		stmt := t.createStmt(c.Keyspace)
		if err := c.execSchemaStmtWithRetry(stmt); err != nil {
			fmt.Printf("error at stmt=%v: %v\n", stmt, err)
			return err
		}
	}

	// Best-effort clean slate. Truncate errors are logged inside truncateTestTables.
	_ = c.truncateTestTables()

	return nil
}

func (c *CassandraClient) TearDown() error {
	if !c.testOnly {
		err := errors.New("DB TearDown() can only be invoked from unit test")
		fmt.Println(err.Error())
		return err
	}

	c.ConcurrentQueries <- true
	defer func() { <-c.ConcurrentQueries }()

	// NOTE: TRUNCATE cannot be used in a batch
	if err := c.truncateTestTables(); err != nil {
		return err
	}

	return nil
}

func (c *CassandraClient) truncateTestTables() error {
	tables, err := xconfSchemaTables()
	if err != nil {
		return err
	}

	for _, t := range tables {
		stmt := fmt.Sprintf(`TRUNCATE "%s"."%s"`, c.Keyspace, t.name)
		if err := c.execSchemaStmtWithRetry(stmt); err != nil {
			// Best-effort truncate for tests: transient replica issues should not fail test setup.
			fmt.Printf("warn at stmt=%v: %v\n", stmt, err)
		}
	}

	return nil
}

func isRetryableSchemaError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "truncate failed on replica") ||
		strings.Contains(errMsg, "no response received from cassandra within timeout period") ||
		strings.Contains(errMsg, "operation timed out") ||
		strings.Contains(errMsg, "connection closed") ||
		strings.Contains(errMsg, "connection reset") ||
		strings.Contains(errMsg, "unavailable")
}

func (c *CassandraClient) execSchemaStmtWithRetry(stmt string, values ...any) error {
	var err error
	for attempt := 1; attempt <= testSchemaMaxRetries; attempt++ {
		err = c.Query(stmt, values...).Exec()
		if err == nil {
			return nil
		}
		if !isRetryableSchemaError(err) || attempt == testSchemaMaxRetries {
			return err
		}
		time.Sleep(time.Duration(attempt) * 200 * time.Millisecond)
	}

	return err
}
