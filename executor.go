// Copyright 2024-present jishaocong0910
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package orm

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"time"
)

type query[E any] struct {
	*executor
	mapEntities []*E
}

func (q *query[E]) Must() *query[E] {
	q.setMust()
	return q
}

func (q *query[E]) Description(desc string) *query[E] {
	q.setDescription(desc)
	return q
}

func (q *query[E]) SqlLogLevel(level LogLevel) *query[E] {
	q.setSqlLogLevel(level)
	return q
}

func (q *query[E]) BuildSql(buildSQL func(b *SQLBuilder)) *query[E] {
	q.setBuildSQL(buildSQL)
	return q
}

func (q *query[E]) Map(entities ...*E) *query[E] {
	q.mapEntities = entities
	return q
}

func (q *query[E]) Do() (entities []*E, err error) {
	rows, columns, cost, cancel, err := q.doQuery()
	if err != nil {
		q.printSqlError(err)
		return []*E{}, checkMust(q.must, err)
	}
	if cancel {
		return []*E{}, nil
	}
	defer func() {
		printWarn(q.ctx, q.db.logger, rows.Close())
	}()

	mp, err := q.db.getMapper(reflect.TypeFor[E]())
	if err != nil {
		q.printSqlError(err)
		return []*E{}, checkMust(q.must, err)
	}

	var rowCount int
	if len(q.mapEntities) > 0 {
		rowCount, err = q._mapToEntities(rows, columns, mp)
	} else {
		rowCount, entities, err = q._mapNewEntities(rows, columns, mp)
	}
	if err != nil {
		q.printSqlError(err)
		return []*E{}, checkMust(q.must, err)
	}
	q.printSqlRowCount(int64(rowCount), cost)
	return
}

func (q *query[E]) _mapToEntities(rows *sql.Rows, columns []string, mp mapper) (rowCount int, err error) {
	buffer := make([]any, 0, len(columns))
	for rows.Next() {
		if len(q.mapEntities) > rowCount {
			e := q.mapEntities[rowCount]
			dest, afterScan := mp.mapping(columns, e, buffer)
			err = rows.Scan(dest...)
			if err != nil {
				return 0, err
			}
			if afterScan != nil {
				afterScan()
			}
		}
		rowCount++
	}
	err = rows.Err()
	if rows.Err() != nil {
		rowCount = -1
	}
	return
}

func (q *query[E]) _mapNewEntities(rows *sql.Rows, columns []string, mp mapper) (rowCount int, entities []*E, err error) {
	buffer := make([]any, 0, len(columns))
	for rows.Next() {
		e := new(E)
		dest, afterScan := mp.mapping(columns, e, buffer)
		err = rows.Scan(dest...)
		if err != nil {
			return 0, []*E{}, err
		}
		if afterScan != nil {
			afterScan()
		}
		entities = append(entities, e)
		rowCount++
	}
	err = rows.Err()
	if err != nil {
		rowCount = -1
		entities = []*E{}
	}
	return
}

func newQuery[E any](executor *executor) *query[E] {
	return &query[E]{executor: executor}
}

type mutation struct {
	*executor
	mapIdentityEntityType reflect.Type
	mapIdentityEntities   []any
}

func (m *mutation) Must() *mutation {
	m.setMust()
	return m
}

func (m *mutation) Description(desc string) *mutation {
	m.setDescription(desc)
	return m
}

func (m *mutation) SqlLogLevel(level LogLevel) *mutation {
	m.setSqlLogLevel(level)
	return m
}

func (m *mutation) BuildSql(buildSQL func(b *SQLBuilder)) *mutation {
	m.setBuildSQL(buildSQL)
	return m
}

func (m *mutation) MapIdentity[E any](entities ...*E) *mutation {
	m.mapIdentityEntityType = reflect.TypeFor[E]()
	m.mapIdentityEntities = make([]any, 0, len(entities))
	for _, e := range entities {
		m.mapIdentityEntities = append(m.mapIdentityEntities, e)
	}
	return m
}

func (m *mutation) Do() (affected int64, err error) {
	result, cost, cancel, err := m.doExec()
	if err != nil {
		m.printSqlError(err)
		return 0, checkMust(m.must, err)
	}
	if cancel {
		return 0, nil
	}
	affected, warn := result.RowsAffected()
	printWarn(m.ctx, m.db.logger, warn)
	m.printSqlAffected(affected, cost)
	m._handleResult(result)
	return
}

func (m *mutation) _handleResult(result sql.Result) {
	if len(m.mapIdentityEntities) == 0 || m.executor.db.getGeneratedKeyMode.Not(GetGeneratedKeyMode_.FirstInsertId, GetGeneratedKeyMode_.LastInsertId) {
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		return
	}
	ei, err := m.db.getEntityInfo(m.mapIdentityEntityType)
	if err != nil {
		return
	}
	if ei.identityInfo == nil {
		return
	}
	for _, entity := range m.mapIdentityEntities {
		v := reflect.ValueOf(entity).Elem()
		field := v.Field(ei.columnToFieldInfoMap[ei.identityInfo.column].index)
		if !field.IsNil() {
			return
		}
	}
	if m.db.getGeneratedKeyMode.Is(GetGeneratedKeyMode_.LastInsertId) {
		id = id - int64(len(m.mapIdentityEntities)-1)*ei.identityInfo.autoStep
	}
	for _, entity := range m.mapIdentityEntities {
		m.populateIdentity(entity, ei, id)
		id += ei.identityInfo.autoStep
	}
}

func (m *mutation) populateIdentity(entity any, ei *entityInfo, id int64) {
	v := reflect.ValueOf(entity).Elem()
	field := v.Field(ei.columnToFieldInfoMap[ei.identityInfo.column].index)
	field.Set(ei.identityInfo.identityConverter(id))
}

func newMutation(executor *executor) *mutation {
	return &mutation{executor: executor}
}

type executor struct {
	ctx         context.Context
	db          *DB
	must        bool
	desc        string
	sqlLogLevel LogLevel
	builder     *SQLBuilder
	buildSQL    func(b *SQLBuilder)
}

func (e *executor) setMust() {
	e.must = true
}

func (e *executor) setDescription(desc string) {
	e.desc = desc
}

func (e *executor) setSqlLogLevel(level LogLevel) {
	e.sqlLogLevel = level
}

func (e *executor) setBuildSQL(buildSQL func(b *SQLBuilder)) {
	e.buildSQL = buildSQL
}

func (e *executor) printSqlRowCount(rowCount int64, cost time.Duration) {
	s, a := e.builder.info()
	printSql(e.ctx, e.db.logger, e.sqlLogLevel, e.desc, s, a, rowCount, -1, cost, nil)
}

func (e *executor) printSqlAffected(affected int64, cost time.Duration) {
	s, a := e.builder.info()
	printSql(e.ctx, e.db.logger, e.sqlLogLevel, e.desc, s, a, -1, affected, cost, nil)
}

func (e *executor) printSqlError(err error) {
	s, a := e.builder.info()
	printSql(e.ctx, e.db.logger, e.sqlLogLevel, e.desc, s, a, -1, -1, -1, err)
}

func (e *executor) doQuery() (*sql.Rows, []string, time.Duration, bool, error) {
	if e.buildSQL == nil {
		return nil, nil, -1, true, nil
	}
	builder := newSQLBuilder(e.db.paramPrefix, e.db.identifierDelimiter)
	e.builder = builder
	e.buildSQL(builder)
	if builder.err != nil {
		return nil, nil, -1, false, builder.err
	}
	if builder.cancel {
		return nil, nil, -1, true, nil
	}

	stmt, err := e._prepare(builder.b.String())
	if err != nil {
		return nil, nil, -1, false, err
	}
	defer func() {
		printWarn(e.ctx, e.db.logger, stmt.Close())
	}()

	start := time.Now()
	rows, err := stmt.QueryContext(e.ctx, convertArgs(builder.args)...)
	if err != nil {
		return nil, nil, -1, false, err
	}
	cost := time.Since(start)

	columns, err := rows.Columns()
	if err != nil { // coverage-ignore
		printWarn(e.ctx, e.db.logger, rows.Close())
		return nil, nil, -1, false, err
	}
	return rows, columns, cost, false, nil
}

func (e *executor) doExec() (sql.Result, time.Duration, bool, error) {
	if e.buildSQL == nil {
		return nil, -1, true, nil
	}
	builder := newSQLBuilder(e.db.paramPrefix, e.db.identifierDelimiter)
	e.builder = builder
	e.buildSQL(builder)
	if builder.err != nil {
		return nil, -1, false, builder.err
	}
	if builder.cancel {
		return nil, -1, true, nil
	}

	stmt, err := e._prepare(builder.b.String())
	if err != nil {
		return nil, -1, false, err
	}
	defer func() {
		printWarn(e.ctx, e.db.logger, stmt.Close())
	}()

	start := time.Now()
	result, err := stmt.ExecContext(e.ctx, convertArgs(builder.args)...)
	if err != nil {
		return nil, -1, false, err
	}
	cost := time.Since(start)

	return result, cost, false, nil
}

func (e *executor) _prepare(sqlStr string) (*sql.Stmt, error) {
	if ts := e.db.getTxState(e.ctx); ts != nil {
		return ts.rawTx.PrepareContext(e.ctx, sqlStr)
	}
	if e.db.rawDB == nil {
		return nil, errors.New("no available *sql.DB")
	}
	return e.db.rawDB.PrepareContext(e.ctx, sqlStr)
}

func newExecutor(ctx context.Context, db *DB) *executor {
	if ctx == nil {
		ctx = context.Background()
	}
	return &executor{
		ctx:         ctx,
		db:          db,
		sqlLogLevel: db.sqlLogLevel,
	}
}
