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
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

func DemandFor[D any]() *Demand {
	return &Demand{t: reflect.TypeFor[D]()}
}

type Demand struct {
	t reflect.Type
}

type find[E any] struct {
	query           *query[E]
	ei              *entityInfo
	selectedColumns []string
	demand          *Demand
	orderBy         *OrderBy
	page            *page
	cond            *Cond
	includeDeleted  bool
	lastClause      string
}

func (f *find[E]) Must() *find[E] {
	f.query.Must()
	return f
}

func (f *find[E]) Description(desc string) *find[E] {
	f.query.Description(desc)
	return f
}

func (f *find[E]) SqlLogLevel(level LogLevel) *find[E] {
	f.query.SqlLogLevel(level)
	return f
}

func (f *find[E]) Select(columns ...string) *find[E] {
	f.selectedColumns = f.ei.convertColumnAliases(columns)
	return f
}

func (f *find[E]) OnDemand(demand *Demand) *find[E] {
	f.demand = demand
	return f
}

func (f *find[E]) Cond(handler func(c *Cond)) *find[E] {
	if handler != nil {
		f.cond = newCond(f.ei)
		handler(f.cond)
	}
	return f
}

func (f *find[E]) OrderBy(handler func(o *OrderBy)) *find[E] {
	if handler != nil {
		f.orderBy = newOrderBy(f.ei)
		handler(f.orderBy)
	}
	return f
}

func (f *find[E]) Page(offset, rowCount int) *find[E] {
	f.page = &page{offset: offset, rowCount: rowCount}
	return f
}

func (f *find[E]) IncludeDeleted() *find[E] {
	f.includeDeleted = true
	return f
}

func (f *find[E]) LastClause(lastClause string) *find[E] {
	f.lastClause = lastClause
	return f
}

func (f *find[E]) Do() (entities []*E, err error) {
	return f.query.BuildSql(func(b *SQLBuilder) {
		if f.cond != nil && f.cond.err != nil {
			b.Error(f.cond.err)
			return
		}
		if f.orderBy != nil && f.orderBy.err != nil {
			b.Error(f.orderBy.err)
			return
		}

		columns := f.ei.getColumns(nil, f.demand, newSet(f.selectedColumns...), nil)
		if len(columns) == 0 {
			columns = f.ei.columns
		}

		b.Text("SELECT ").ForEach(b.Sep(", "), columns, func(_ int, column string) {
			b.Quote(column)
		}).Text(" FROM ").Quote(f.ei.table).accept(where{
			cond:           f.cond,
			policy:         f.ei.deleteSoftlyPolicy,
			includeDeleted: f.includeDeleted,
		}).accept(f.orderBy)

		if f.page != nil {
			f.page.pageMode = f.query.db.pageMode
			b.accept(f.page)
		}

		if f.lastClause != "" {
			b.Text(" ").Text(f.lastClause)
		}
	}).Do()
}

func newFind[E any](ctx context.Context, db *DB) *find[E] {
	ei, err := db.getEntityInfo(reflect.TypeFor[E]())
	if err != nil {
		panic(err)
	}
	return &find[E]{query: db.Query[E](ctx), ei: ei}
}

type findOne[E any] struct {
	find    *find[E]
	lenient bool
}

func (f *findOne[E]) Must() *findOne[E] {
	f.find.Must()
	return f
}

func (f *findOne[E]) Description(desc string) *findOne[E] {
	f.find.Description(desc)
	return f
}

func (f *findOne[E]) SqlLogLevel(level LogLevel) *findOne[E] {
	f.find.SqlLogLevel(level)
	return f
}

func (f *findOne[E]) Select(columns ...string) *findOne[E] {
	f.find.Select(columns...)
	return f
}

func (f *findOne[E]) OnDemand(demand *Demand) *findOne[E] {
	f.find.OnDemand(demand)
	return f
}

func (f *findOne[E]) Cond(handler func(c *Cond)) *findOne[E] {
	f.find.Cond(handler)
	return f
}

func (f *findOne[E]) OrderBy(handler func(o *OrderBy)) *findOne[E] {
	f.find.OrderBy(handler)
	return f
}

func (f *findOne[E]) Page(offset, rowCount int) *findOne[E] {
	f.find.Page(offset, rowCount)
	return f
}

func (f *findOne[E]) IncludeDeleted() *findOne[E] {
	f.find.IncludeDeleted()
	return f
}

func (f *findOne[E]) LastClause(lastClause string) *findOne[E] {
	f.find.LastClause(lastClause)
	return f
}

func (f *findOne[E]) Lenient() *findOne[E] {
	f.lenient = true
	return f
}

func (f *findOne[E]) Do() (e *E, err error) {
	entities, err := f.find.Do()
	var fst *E
	if len(entities) > 0 {
		if len(entities) > 1 && !f.lenient {
			err = errors.New("return more than one row")
		}
		fst = entities[0]
	}
	return fst, checkMust(f.find.query.must, err)
}

func newFindOne[E any](ctx context.Context, db *DB) *findOne[E] {
	return &findOne[E]{find: newFind[E](ctx, db)}
}

type insert[E any] struct {
	executor        *executor
	ei              *entityInfo
	entities        []*E
	requiredColumns []string
}

func (i *insert[E]) Must() *insert[E] {
	i.executor.setMust()
	return i
}

func (i *insert[E]) Description(desc string) *insert[E] {
	i.executor.setDescription(desc)
	return i
}

func (i *insert[E]) SqlLogLevel(level LogLevel) *insert[E] {
	i.executor.setSqlLogLevel(level)
	return i
}

func (i *insert[E]) Entities(entities ...*E) *insert[E] {
	i.entities = entities
	return i
}

func (i *insert[E]) Required(columns ...string) *insert[E] {
	i.requiredColumns = i.ei.convertColumnAliases(columns)
	return i
}

func (i *insert[E]) Do() (affected int64, err error) {
	if len(i.entities) == 0 {
		return 0, nil
	}

	am := i._getAssignedManager()
	if len(i.ei.insertAutoColumns) > 0 {
		switch i.executor.db.getGeneratedKeyMode.ID {
		case GetGeneratedKeyMode_.FirstInsertId.ID, GetGeneratedKeyMode_.LastInsertId.ID:
			return i._doGetGeneratedKeyByIdentity(am)
		case GetGeneratedKeyMode_.InsertReturning.ID:
			return i._doGetGeneratedKeyByInsertReturning(am)
		case GetGeneratedKeyMode_.SQLServer.ID:
			return i._doGetGeneratedKeyForSQLServer(am)
		case GetGeneratedKeyMode_.Oracle.ID:
			return i._doGetGeneratedKeyForOracle(am)
		}
	}
	return i._doDefault(am)
}

func (i *insert[E]) _doDefault(am *insertAssignedManager[E]) (int64, error) {
	if len(i.entities) > 1 && i.executor.db.insertAllMode {
		return i._doInsertAllMode(am)
	}
	return newMutation(i.executor).BuildSql(func(b *SQLBuilder) {
		i._writeColumnList(b, am.insertedColumns)
		i._writeValuesListAndSetArgs(b, am)
	}).Do()
}

// 专门兼容Oracle
func (i *insert[E]) _doInsertAllMode(am *insertAssignedManager[E]) (int64, error) {
	return newMutation(i.executor).BuildSql(func(b *SQLBuilder) {
		b.Text("INSERT ALL ").ForEach(b.Sep(" "), i.entities, func(j int, entity *E) {
			b.Text("INTO ").Quote(i.ei.table).ForEach(b.SepWrap("(", ", ", ")"), am.insertedColumns, func(_ int, column string) {
				b.Quote(column)
			})
			b.Text(" VALUES").ForEach(b.SepWrap("(", ", ", ")"), am.insertedColumns, func(_ int, column string) {
				b.accept(am.getValueWriter(column, j))
			})
		})
		b.Text(" SELECT 1 FROM DUAL")
	}).Do()
}

func (i *insert[E]) _doGetGeneratedKeyByIdentity(am *insertAssignedManager[E]) (int64, error) {
	return newMutation(i.executor).MapIdentity[E](i.entities...).BuildSql(func(b *SQLBuilder) {
		i._writeColumnList(b, am.insertedColumns)
		i._writeValuesListAndSetArgs(b, am)
	}).Do()
}

func (i *insert[E]) _doGetGeneratedKeyByInsertReturning(am *insertAssignedManager[E]) (affected int64, err error) {
	_, err = newQuery[E](i.executor).Map(i.entities...).BuildSql(func(b *SQLBuilder) {
		i._writeColumnList(b, am.insertedColumns)
		i._writeValuesListAndSetArgs(b, am)
		b.ForEach(b.SepWrapOpt(" RETURNING ", ", ", ""), i.ei.insertAutoColumns, func(_ int, column string) {
			b.Quote(column)
		})
	}).Do()
	if err == nil {
		affected = int64(len(i.entities))
	}
	return
}

func (i *insert[E]) _doGetGeneratedKeyForSQLServer(am *insertAssignedManager[E]) (affected int64, err error) {
	_, err = newQuery[E](i.executor).Map(i.entities...).BuildSql(func(b *SQLBuilder) {
		i._writeColumnList(b, am.insertedColumns)
		b.ForEach(b.SepWrapOpt(" OUTPUT ", ", ", ""), i.ei.insertAutoColumns, func(_ int, column string) {
			b.Text("INSERTED.").Quote(column)
		})
		i._writeValuesListAndSetArgs(b, am)
	}).Do()
	if err == nil {
		affected = int64(len(i.entities))
	}
	return
}

func (i *insert[E]) _doGetGeneratedKeyForOracle(am *insertAssignedManager[E]) (affected int64, err error) {
	if i.ei.identityInfo == nil {
		return i._doDefault(am)
	}

	if slices.Contains(am.insertedColumns, i.ei.identityInfo.column) {
		return i._doDefault(am)
	}

	if len(i.entities) > 1000 {
		return 0, checkMust(i.executor.must, errors.New("entity count cannot exceed 1000 in Oracle"))
	}

	m := newMutation(i.executor)

	if len(i.entities) == 1 {
		var id int64
		_, err = m.BuildSql(func(b *SQLBuilder) {
			i._writeColumnList(b, am.insertedColumns)
			i._writeValuesListAndSetArgs(b, am)
			b.Text(" RETURNING ").Quote(i.ei.identityInfo.column).Text(" INTO :out_id")
			b.Args(sql.Named("out_id", sql.Out{Dest: &id}))
		}).Do()
		if err == nil {
			m.populateIdentity(i.entities[0], i.ei, id)
		}
	} else {
		results := string(make([]byte, 32767))
		_, err = m.BuildSql(func(b *SQLBuilder) {
			b.Text("DECLARE l_id NUMBER; l_results VARCHAR2(32767) := ''; BEGIN SAVEPOINT insert_sp;")
			for j := 0; j < len(i.entities); j++ {
				b.Text(" ")
				i._writeColumnList(b, am.insertedColumns)
				b.ForEach(b.SepWrap(" VALUES(", ", ", ")"), am.insertedColumns, func(_ int, column string) {
					b.accept(am.getValueWriter(column, j))
				}).Text(" RETURNING ").Quote(i.ei.identityInfo.column).Text(" INTO l_id; l_results := l_results || ',' || TO_CHAR(l_id);")
			}
			b.Text(" :out_results := l_results; EXCEPTION WHEN OTHERS THEN ROLLBACK TO insert_sp; RAISE; END;")
			b.Args(sql.Named("out_results", sql.Out{Dest: &results}))
		}).Do()
		if err == nil {
			for j, r := range strings.Split(results, ",")[1:] {
				id, _ := strconv.ParseInt(r, 10, 64)
				m.populateIdentity(i.entities[j], i.ei, id)
			}
		}
	}
	if err == nil {
		affected = int64(len(i.entities))
	}
	return
}

func (i *insert[E]) _writeColumnList(b *SQLBuilder, insertedColumns []string) {
	b.Text("INSERT INTO ").Quote(i.ei.table).ForEach(b.SepWrap("(", ", ", ")"), insertedColumns, func(_ int, column string) {
		b.Quote(column)
	})
}

func (i *insert[E]) _writeValuesListAndSetArgs(b *SQLBuilder, am *insertAssignedManager[E]) {
	b.Text(" VALUES").ForEach(b.Sep(", "), i.entities, func(i int, entity *E) {
		b.ForEach(b.SepWrap("(", ", ", ")"), am.insertedColumns, func(_ int, column string) {
			b.accept(am.getValueWriter(column, i))
		})
	})
}

func (i *insert[E]) _getAssignedManager() *insertAssignedManager[E] {
	insertedColumns := i.ei.getColumns(i.entities[0], nil,
		newSet(i.requiredColumns...).concat(i.ei.insertPolicy.forceColumnSet, i.ei.insertPolicy.defaultColumnSet),
		i.ei.insertPolicy.ignoredColumnSet)

	entityValueMaps := make([]map[string]any, 0, len(i.entities))
	for _, entity := range i.entities {
		entityValueMaps = append(entityValueMaps, i.ei.getValueMap(entity, insertedColumns))
	}
	return &insertAssignedManager[E]{
		i:               i,
		insertedColumns: insertedColumns,
		entityValueMaps: entityValueMaps,
		policyManager:   newPolicyAssignedManager(i.executor.ctx, i.ei.insertPolicy),
	}
}

func newInsert[E any](ctx context.Context, db *DB) *insert[E] {
	ei, err := db.getEntityInfo(reflect.TypeFor[E]())
	if err != nil {
		panic(err)
	}
	return &insert[E]{executor: newExecutor(ctx, db), ei: ei}
}

type update[E any] struct {
	mutation        *mutation
	ei              *entityInfo
	entity          *E
	demand          *Demand
	assignment      *Assignment
	requiredColumns []string
	cond            *Cond
	includeDeleted  bool
	skipSafety      bool
}

func (u *update[E]) Must() *update[E] {
	u.mutation.Must()
	return u
}

func (u *update[E]) Description(desc string) *update[E] {
	u.mutation.Description(desc)
	return u
}

func (u *update[E]) SqlLogLevel(level LogLevel) *update[E] {
	u.mutation.SqlLogLevel(level)
	return u
}

func (u *update[E]) Entity(entity *E) *update[E] {
	u.entity = entity
	return u
}

func (u *update[E]) OnDemand(demand *Demand) *update[E] {
	u.demand = demand
	return u
}

func (u *update[E]) Assignment(handler func(a *Assignment)) *update[E] {
	if handler != nil {
		u.assignment = newAssignment(u.ei)
		handler(u.assignment)
	}
	return u
}

func (u *update[E]) Required(columns ...string) *update[E] {
	u.requiredColumns = u.ei.convertColumnAliases(columns)
	return u
}

func (u *update[E]) Cond(handler func(c *Cond)) *update[E] {
	if handler != nil {
		u.cond = newCond(u.ei)
		handler(u.cond)
	}
	return u
}

func (u *update[E]) IncludeDeleted() *update[E] {
	u.includeDeleted = true
	return u
}

func (u *update[E]) SkipSafety() *update[E] {
	u.skipSafety = true
	return u
}

func (u *update[E]) Do() (affected int64, err error) {
	return u.mutation.BuildSql(func(b *SQLBuilder) {
		if u.cond != nil && u.cond.err != nil {
			b.Error(u.cond.err)
			return
		}
		if u.assignment != nil && u.assignment.err != nil {
			b.Error(u.assignment.err)
			return
		}
		if u.entity == nil && u.assignment.isEmpty() {
			b.Cancel()
			return
		}

		updatedColumns := u.ei.getColumns(u.entity, u.demand,
			newSet(u.requiredColumns...).concat(u.assignment.columnSet(), u.ei.updatePolicy.forceColumnSet, u.ei.updatePolicy.defaultColumnSet),
			u.ei.updatePolicy.ignoredColumnSet)
		if len(updatedColumns) == 0 {
			b.Cancel()
			return
		}

		am := u._getAssignedManager(updatedColumns)
		c := newCond(nil)
		if len(u.ei.pkColumns) > 0 && u.entity != nil {
			for _, column := range u.ei.pkColumns {
				if v := am.getValue(column); v != nil {
					c.Eq(column, v)
				}
			}
		}
		c.add(u.cond)

		b.Text("UPDATE ").Quote(u.ei.table).Text(" SET ").ForEach(b.Sep(", "), updatedColumns, func(_ int, column string) {
			b.Quote(column).Text(" = ").accept(am.getValueWriter(column))
		}).accept(where{
			cond:           c,
			policy:         u.ei.deleteSoftlyPolicy,
			includeDeleted: u.includeDeleted,
			safety:         !u.skipSafety,
		})
	}).Do()
}

func (u *update[E]) _getAssignedManager(updatedColumns []string) *updateAssignedManager {
	return &updateAssignedManager{
		entityValueMap: u.ei.getValueMap(u.entity, updatedColumns, u.ei.pkColumns),
		assignment:     u.assignment,
		policyManager:  newPolicyAssignedManager(u.mutation.ctx, u.ei.updatePolicy),
	}
}

func newUpdate[E any](ctx context.Context, db *DB) *update[E] {
	ei, err := db.getEntityInfo(reflect.TypeFor[E]())
	if err != nil {
		panic(err)
	}
	return &update[E]{mutation: db.Mutation(ctx), ei: ei}
}

type updateBatch[E any] struct {
	mutation        *mutation
	ei              *entityInfo
	entities        []*E
	demand          *Demand
	assignment      *Assignment
	requiredColumns []string
	cond            *Cond
	includeDeleted  bool
}

func (u *updateBatch[E]) Must() *updateBatch[E] {
	u.mutation.Must()
	return u
}

func (u *updateBatch[E]) Description(desc string) *updateBatch[E] {
	u.mutation.Description(desc)
	return u
}

func (u *updateBatch[E]) SqlLogLevel(level LogLevel) *updateBatch[E] {
	u.mutation.SqlLogLevel(level)
	return u
}

func (u *updateBatch[E]) Entities(entities ...*E) *updateBatch[E] {
	u.entities = entities
	return u
}

func (u *updateBatch[E]) Required(columns ...string) *updateBatch[E] {
	u.requiredColumns = u.ei.convertColumnAliases(columns)
	return u
}

func (u *updateBatch[E]) OnDemand(demand *Demand) *updateBatch[E] {
	u.demand = demand
	return u
}

func (u *updateBatch[E]) Assignment(handler func(a *Assignment)) *updateBatch[E] {
	if handler != nil {
		u.assignment = newAssignment(u.ei)
		handler(u.assignment)
	}
	return u
}

func (u *updateBatch[E]) Cond(handler func(c *Cond)) *updateBatch[E] {
	if handler != nil {
		u.cond = newCond(u.ei)
		handler(u.cond)
	}
	return u
}

func (u *updateBatch[E]) IncludeDeleted() *updateBatch[E] {
	u.includeDeleted = true
	return u
}

func (u *updateBatch[E]) Do() (affected int64, err error) {
	return u.mutation.BuildSql(func(b *SQLBuilder) {
		if u.cond != nil && u.cond.err != nil {
			b.Error(u.cond.err)
			return
		}

		if u.assignment != nil && u.assignment.err != nil {
			b.Error(u.assignment.err)
			return
		}

		if len(u.entities) == 0 {
			b.Cancel()
			return
		}

		if len(u.ei.pkColumns) != 1 {
			b.Error(errors.New("\"" + u.ei.typ.String() + "\" must have exactly one field with the \"pk\" tag"))
			return
		}

		pkColumn := u.ei.pkColumns[0]
		updatedColumns := u.ei.getColumns(u.entities[0], u.demand,
			newSet(u.requiredColumns...).concat(u.assignment.columnSet(), u.ei.updatePolicy.forceColumnSet, u.ei.updatePolicy.defaultColumnSet),
			u.ei.updatePolicy.ignoredColumnSet)
		if len(updatedColumns) == 0 {
			b.Cancel()
			return
		}

		am := u._getAssignedManager(updatedColumns)
		pkValues := make([]any, 0, len(u.entities))
		for i := 0; i < len(u.entities); i++ {
			pkValue := am.getValue(pkColumn, i)
			if pkValue == nil {
				b.Error(fmt.Errorf("field '%s' is nil at index %d of entities", u.ei.columnToFieldInfoMap[pkColumn].name, i))
				return
			}
			pkValues = append(pkValues, pkValue)
		}

		b.Text("UPDATE ").Quote(u.ei.table).Text(" SET ").ForEach(b.Sep(", "), updatedColumns, func(i int, column string) {
			b.Quote(column).Text(" = ").accept(am.getValueWriter(column, pkColumn))
		})

		c := newCond(nil)
		if len(u.entities) == 1 {
			c = c.Eq(pkColumn, pkValues[0]).add(u.cond)
		} else {
			c = c.In(pkColumn, pkValues).add(u.cond)
		}
		b.accept(where{
			cond:           c,
			policy:         u.ei.deleteSoftlyPolicy,
			includeDeleted: u.includeDeleted,
			safety:         true,
		})
	}).Do()
}

func (u *updateBatch[E]) _getAssignedManager(updateColumns []string) *updateBatchAssignedManager {
	entityValueMaps := make([]map[string]any, 0, len(u.entities))
	for _, entity := range u.entities {
		entityValueMaps = append(entityValueMaps, u.ei.getValueMap(entity, updateColumns, u.ei.pkColumns))
	}

	return &updateBatchAssignedManager{
		entityValueMaps: entityValueMaps,
		assignment:      u.assignment,
		policyManager:   newPolicyAssignedManager(u.mutation.ctx, u.ei.updatePolicy),
	}
}

func newUpdateBatch[E any](ctx context.Context, db *DB) *updateBatch[E] {
	ei, err := db.getEntityInfo(reflect.TypeFor[E]())
	if err != nil {
		panic(err)
	}
	return &updateBatch[E]{mutation: db.Mutation(ctx), ei: ei}
}

type delete[E any] struct {
	mutation   *mutation
	ei         *entityInfo
	cond       *Cond
	skipSafety bool
}

func (d *delete[E]) Must() *delete[E] {
	d.mutation.Must()
	return d
}

func (d *delete[E]) Description(desc string) *delete[E] {
	d.mutation.Description(desc)
	return d
}

func (d *delete[E]) SqlLogLevel(level LogLevel) *delete[E] {
	d.mutation.SqlLogLevel(level)
	return d
}

func (d *delete[E]) Cond(handler func(c *Cond)) *delete[E] {
	if handler != nil {
		d.cond = newCond(d.ei)
		handler(d.cond)
	}
	return d
}

func (d *delete[E]) SkipSafety() *delete[E] {
	d.skipSafety = true
	return d
}

func (d *delete[E]) Do() (affected int64, err error) {
	return d.mutation.BuildSql(func(b *SQLBuilder) {
		if d.cond != nil && d.cond.err != nil {
			b.Error(d.cond.err)
			return
		}

		b.Text("DELETE FROM ").Quote(d.ei.table).accept(where{
			cond:   d.cond,
			safety: !d.skipSafety,
		})
	}).Do()
}

func newDelete[E any](ctx context.Context, db *DB) *delete[E] {
	ei, err := db.getEntityInfo(reflect.TypeFor[E]())
	if err != nil {
		panic(err)
	}
	return &delete[E]{mutation: db.Mutation(ctx), ei: ei}
}

type deleteSoftly[E any] struct {
	mutation   *mutation
	ei         *entityInfo
	assignment *Assignment
	cond       *Cond
	skipSafety bool
}

func (d *deleteSoftly[E]) Must() *deleteSoftly[E] {
	d.mutation.Must()
	return d
}

func (d *deleteSoftly[E]) Description(desc string) *deleteSoftly[E] {
	d.mutation.Description(desc)
	return d
}

func (d *deleteSoftly[E]) SqlLogLevel(level LogLevel) *deleteSoftly[E] {
	d.mutation.SqlLogLevel(level)
	return d
}

func (d *deleteSoftly[E]) Assignment(handler func(a *Assignment)) *deleteSoftly[E] {
	if handler != nil {
		d.assignment = newAssignment(d.ei)
		handler(d.assignment)
	}
	return d
}

func (d *deleteSoftly[E]) Cond(handler func(c *Cond)) *deleteSoftly[E] {
	if handler != nil {
		d.cond = newCond(d.ei)
		handler(d.cond)
	}
	return d
}

func (d *deleteSoftly[E]) SkipSafety() *deleteSoftly[E] {
	d.skipSafety = true
	return d
}

func (d *deleteSoftly[E]) Do() (affected int64, err error) {
	return d.mutation.BuildSql(func(b *SQLBuilder) {
		if d.cond != nil && d.cond.err != nil {
			b.Error(d.cond.err)
			return
		}

		if d.assignment != nil && d.assignment.err != nil {
			b.Error(d.assignment.err)
			return
		}

		b.Text("UPDATE ").Quote(d.ei.table).Text(" SET ").Quote(d.ei.deleteSoftlyPolicy.deletedColumn).Text(" = ")

		switch d.ei.deleteSoftlyPolicy.mode.ID {
		case deleteSoftlyMode_.assignedPk.ID:
			b.Quote(d.ei.deleteSoftlyPolicy.pkColumn)
		case deleteSoftlyMode_.assignedNull.ID:
			b.Text("NULL")
		default:
			b.Error(errors.New("delete softly mode is undefined"))
			return
		}

		if d.assignment != nil {
			for _, column := range d.assignment.columns {
				b.Text(", ").Quote(column).Text(" = ").accept(d.assignment.valueWriterMap[column])
			}
		}

		b.accept(where{
			cond:   d.cond,
			policy: d.ei.deleteSoftlyPolicy,
			safety: !d.skipSafety,
		})
	}).Do()
}

func newDeleteSoftly[E any](ctx context.Context, db *DB) *deleteSoftly[E] {
	ei, err := db.getEntityInfo(reflect.TypeFor[E]())
	if err != nil {
		panic(err)
	}
	return &deleteSoftly[E]{mutation: db.Mutation(ctx), ei: ei}
}

type count[E any] struct {
	query          *query[Tuple[int64]]
	ei             *entityInfo
	cond           *Cond
	includeDeleted bool
}

func (c *count[E]) Must() *count[E] {
	c.query.Must()
	return c
}

func (c *count[E]) Description(desc string) *count[E] {
	c.query.Description(desc)
	return c
}

func (c *count[E]) SqlLogLevel(level LogLevel) *count[E] {
	c.query.SqlLogLevel(level)
	return c
}

func (c *count[E]) Cond(handler func(c *Cond)) *count[E] {
	if handler != nil {
		c.cond = newCond(c.ei)
		handler(c.cond)
	}
	return c
}

func (c *count[E]) IncludeDeleted() *count[E] {
	c.includeDeleted = true
	return c
}

func (c *count[E]) Do() (num int64, err error) {
	entities, err := c.query.BuildSql(func(b *SQLBuilder) {
		if c.cond != nil && c.cond.err != nil {
			b.Error(c.cond.err)
			return
		}

		b.Text("SELECT COUNT(*) FROM ").Quote(c.ei.table).accept(where{
			cond:           c.cond,
			policy:         c.ei.deleteSoftlyPolicy,
			includeDeleted: c.includeDeleted,
		})
	}).Do()
	if err == nil {
		num = entities[0].Field
	}
	return
}

func newCount[E any](ctx context.Context, db *DB) *count[E] {
	ei, err := db.getEntityInfo(reflect.TypeFor[E]())
	if err != nil {
		panic(err)
	}
	return &count[E]{query: db.Query[Tuple[int64]](ctx), ei: ei}
}

func newAssignment(ei *entityInfo) *Assignment {
	return &Assignment{ei: ei, valueWriterMap: make(map[string]valueWriter)}
}

type Assignment struct {
	ei             *entityInfo
	columns        []string
	valueWriterMap map[string]valueWriter
	err            error
}

func (a *Assignment) SetValue(column string, value any) *Assignment {
	column = a.ei.convertColumnAlias(column)
	if _, ok := a.valueWriterMap[column]; !ok {
		a.columns = append(a.columns, column)
	}
	a.valueWriterMap[column] = assignedValue{value: value}
	return a
}

func (a *Assignment) SetExpr(column string, handler func(e *Expr)) *Assignment {
	column = a.ei.convertColumnAlias(column)
	if _, ok := a.valueWriterMap[column]; !ok {
		a.columns = append(a.columns, column)
	}
	e := &Expr{}
	if handler != nil {
		handler(e)
	}
	a.valueWriterMap[column] = assignedExpr{expr: e}
	return a
}

func (a *Assignment) Error(err error) {
	a.err = err
}

func (a *Assignment) isEmpty() bool {
	return a == nil || len(a.valueWriterMap) == 0
}

func (a *Assignment) columnSet() set[string] {
	if a.isEmpty() {
		return nil
	}
	return newSet(a.columns...)
}

type valueWriter interface {
	sqlWriter
}

type assignedValue struct {
	value any
}

func (a assignedValue) writeSQL(b *SQLBuilder) {
	if a.value == nil {
		b.Text("NULL")
	} else {
		b.Arg(a.value)
	}
}

type assignedExpr struct {
	expr *Expr
}

func (a assignedExpr) writeSQL(b *SQLBuilder) {
	a.expr.writeSQL(b)
}

type assignedCases struct {
	pkColumn  string
	caseItems []assignedCaseItem
}

func (a assignedCases) writeSQL(b *SQLBuilder) {
	b.Text("CASE ").Quote(a.pkColumn)
	for _, item := range a.caseItems {
		b.accept(item)
	}
	b.Text(" END")
}

type assignedCaseItem struct {
	caseValue any
	thenValue valueWriter
}

func (a assignedCaseItem) writeSQL(b *SQLBuilder) {
	b.Text(" WHEN ").Arg(a.caseValue).Text(" THEN ").accept(a.thenValue)
}

type insertAssignedManager[E any] struct {
	i               *insert[E]
	insertedColumns []string
	entityValueMaps []map[string]any
	policyManager   *policyAssignedManager
}

func (m *insertAssignedManager[E]) getValueWriter(column string, entityIndex int) valueWriter {
	if m.policyManager.policy.forceColumnSet.contains(column) {
		vw := m.policyManager.getPolicyValueWriter(column)
		m._populateEntity(column, entityIndex, vw)
		return vw
	}
	if value, ok := m.entityValueMaps[entityIndex][column]; ok {
		return assignedValue{value: value}
	}
	if m.policyManager.policy.defaultColumnSet.contains(column) {
		vw := m.policyManager.getPolicyValueWriter(column)
		m._populateEntity(column, entityIndex, vw)
		return vw
	}
	return assignedValue{value: nil}
}

func (m *insertAssignedManager[E]) _populateEntity(column string, entityIndex int, vw valueWriter) {
	assigned, ok := vw.(assignedValue)
	if !ok || assigned.value == nil {
		return
	}

	value := reflect.ValueOf(assigned.value)
	if isValidKind(value.Kind()) && value.IsNil() {
		return
	}

	field := reflect.ValueOf(m.i.entities[entityIndex]).Elem().Field(m.i.ei.columnToFieldInfoMap[column].index)
	switch field.Kind() {
	case reflect.Pointer:
		targetType := field.Type().Elem()
		value = reflect.Indirect(value)
		valueType := value.Type()
		if valueType == targetType {
			p := reflect.New(targetType)
			p.Elem().Set(value)
			field.Set(p)
			return
		}
		if isImplementConverter(field.Type()) || isImplementValuer(field.Type()) ||
			isImplementConverter(valueType) || isImplementValuer(valueType) {
			return
		}

		var canConvert bool
		switch targetType.Kind() {
		case reflect.String, reflect.Bool:
			canConvert = value.Kind() == targetType.Kind()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			canConvert = value.CanInt() && !targetType.OverflowInt(value.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			canConvert = value.CanUint() && !targetType.OverflowUint(value.Uint())
		case reflect.Float32, reflect.Float64:
			canConvert = value.CanFloat() && valueType.Bits() <= targetType.Bits()
		case reflect.Array:
			canConvert = value.Kind() == reflect.Array && valueType.ConvertibleTo(targetType)
		}

		if canConvert {
			p := reflect.New(targetType)
			p.Elem().Set(value.Convert(targetType))
			field.Set(p)
		}
	case reflect.Slice, reflect.Map:
		targetType := field.Type()
		valueType := value.Type()
		if valueType == targetType {
			field.Set(value)
			return
		}
		if isImplementConverter(field.Type()) || isImplementValuer(field.Type()) ||
			isImplementConverter(valueType) || isImplementValuer(valueType) {
			return
		}
		if valueType.AssignableTo(targetType) {
			field.Set(value)
		}
	}
}

type updateAssignedManager struct {
	entityValueMap map[string]any
	assignment     *Assignment
	policyManager  *policyAssignedManager
}

func (m *updateAssignedManager) getValue(column string) any {
	return m.entityValueMap[column]
}

func (m *updateAssignedManager) getValueWriter(column string) valueWriter {
	if m.policyManager.policy.forceColumnSet.contains(column) {
		return m.policyManager.getPolicyValueWriter(column)
	}
	if m.assignment != nil {
		if vw, ok := m.assignment.valueWriterMap[column]; ok {
			return vw
		}
	}
	if value, ok := m.entityValueMap[column]; ok {
		return assignedValue{value: value}
	}
	if m.policyManager.policy.defaultColumnSet.contains(column) {
		return m.policyManager.getPolicyValueWriter(column)
	}
	return assignedValue{value: nil}
}

type updateBatchAssignedManager struct {
	entityValueMaps []map[string]any
	assignment      *Assignment
	policyManager   *policyAssignedManager
}

func (m *updateBatchAssignedManager) getValue(column string, entityIndex int) any {
	return m.entityValueMaps[entityIndex][column]
}

func (m *updateBatchAssignedManager) getValueWriter(column string, pkColumn string) valueWriter {
	if m.policyManager.policy.forceColumnSet.contains(column) {
		if len(m.entityValueMaps) == 1 || m.policyManager.policy.reusedColumnSet.contains(column) {
			return m.policyManager.getPolicyValueWriter(column)
		}
		caseItems := make([]assignedCaseItem, 0, len(m.entityValueMaps))
		for _, entityValueMap := range m.entityValueMaps {
			caseItems = append(caseItems, assignedCaseItem{
				caseValue: entityValueMap[pkColumn],
				thenValue: m.policyManager.getPolicyValueWriter(column),
			})
		}
		return assignedCases{pkColumn: pkColumn, caseItems: caseItems}
	}
	if m.assignment != nil {
		if vw, ok := m.assignment.valueWriterMap[column]; ok {
			return vw
		}
	}
	if len(m.entityValueMaps) == 1 {
		if value, ok := m.entityValueMaps[0][column]; ok {
			return assignedValue{value: value}
		}
		if m.policyManager.policy.defaultColumnSet.contains(column) {
			return m.policyManager.getPolicyValueWriter(column)
		}
	} else {
		allNil := true
		caseItems := make([]assignedCaseItem, 0, len(m.entityValueMaps))
		for _, entityValueMap := range m.entityValueMaps {
			var thenValue valueWriter
			if value, ok := entityValueMap[column]; ok {
				thenValue = assignedValue{value: value}
			} else if m.policyManager.policy.defaultColumnSet.contains(column) {
				thenValue = m.policyManager.getPolicyValueWriter(column)
			} else {
				thenValue = assignedValue{value: value}
			}

			caseItems = append(caseItems, assignedCaseItem{
				caseValue: entityValueMap[pkColumn],
				thenValue: thenValue,
			})

			if v, ok := thenValue.(assignedValue); !ok || v.value != nil {
				allNil = false
			}
		}
		if allNil {
			return assignedValue{value: nil}
		}
		return assignedCases{pkColumn: pkColumn, caseItems: caseItems}
	}
	return assignedValue{value: nil}
}

func newPolicyAssignedManager(ctx context.Context, policy assignedPolicy) *policyAssignedManager {
	return &policyAssignedManager{
		ctx:                     ctx,
		policy:                  policy,
		reusePolicyValueWriters: make(map[string]valueWriter, len(policy.reusedColumnSet)),
	}
}

type policyAssignedManager struct {
	ctx                     context.Context
	policy                  assignedPolicy
	reusePolicyValueWriters map[string]valueWriter
}

func (m *policyAssignedManager) getPolicyValueWriter(column string) valueWriter {
	if vw, ok := m.reusePolicyValueWriters[column]; ok {
		return vw
	}
	var vw valueWriter
	p := m.policy.assignedValueMap[column]
	if p.isText {
		vw = assignedExpr{expr: (&Expr{}).Text(p.textHandler(m.ctx))}
	} else {
		vw = assignedValue{value: p.valueHandler(m.ctx)}
	}
	if m.policy.reusedColumnSet.contains(column) {
		m.reusePolicyValueWriters[column] = vw
	}
	return vw
}

type where struct {
	policy         deleteSoftlyPolicy
	cond           *Cond
	includeDeleted bool
	safety         bool
}

func (w where) writeSQL(b *SQLBuilder) {
	c := w.cond
	if c.isEmpty() {
		if w.safety {
			b.Error(errors.New("full table modification blocked"))
			return
		}
	}
	if w.policy.mode.IsPresent() && !w.includeDeleted {
		c = newCond(nil).add(w.cond).Eq(w.policy.deletedColumn, w.policy.normalValue)
	}
	if !c.isEmpty() {
		b.Text(" WHERE ").accept(c)
	}
}

type OrderBy struct {
	ei    *entityInfo
	items []orderByItem
	err   error
}

func (o *OrderBy) Asc(column string) *OrderBy {
	o.items = append(o.items, orderByItem{column: o.ei.convertColumnAlias(column), seq: "ASC"})
	return o
}

func (o *OrderBy) Desc(column string) *OrderBy {
	o.items = append(o.items, orderByItem{column: o.ei.convertColumnAlias(column), seq: "DESC"})
	return o
}

func (o *OrderBy) Error(err error) {
	o.err = err
}

func (o *OrderBy) writeSQL(b *SQLBuilder) {
	if o != nil && len(o.items) > 0 {
		b.Text(" ORDER BY ").ForEach(b.Sep(", "), o.items, func(_ int, item orderByItem) {
			b.accept(item)
		})
	}
}

func newOrderBy(ei *entityInfo) *OrderBy {
	return &OrderBy{ei: ei}
}

type orderByItem struct {
	column string
	seq    string
}

func (o orderByItem) writeSQL(b *SQLBuilder) {
	b.Quote(o.column).Text(" ").Text(o.seq)
}

type page struct {
	pageMode         PageMode
	offset, rowCount int
}

func (p page) writeSQL(b *SQLBuilder) {
	if p.pageMode.IsPresent() {
		p.pageMode.writeSQL(b, p.offset, p.rowCount)
	}
}

type Expr struct {
	items []any
	args  []any
}

func (e *Expr) Text(str string) *Expr {
	e.items = append(e.items, str)
	return e
}

func (e *Expr) Arg(a any) *Expr {
	e.args = append(e.args, a)
	e.items = append(e.items, len(e.args)-1)
	return e
}

func (e *Expr) writeSQL(b *SQLBuilder) {
	for _, item := range e.items {
		if i, ok := item.(int); ok {
			b.Arg(e.args[i])
		} else {
			b.Text(item.(string))
		}
	}
}

type Cond struct {
	condBase
	hasOr   bool
	hasExpr bool
	nextNot bool
	nextOr  bool
	items   []condItem
	err     error
}

func (c *Cond) writeSQL(b *SQLBuilder) {
	if c != nil && len(c.items) > 0 {
		c.writeWrap(b, func() {
			for i, item := range c.items {
				if i != 0 {
					if item.isOr() {
						b.Text(" OR ")
					} else {
						b.Text(" AND ")
					}
				}
				b.accept(item)
			}
		})
	}
}

func (c *Cond) isEmpty() bool {
	if c != nil {
		for _, item := range c.items {
			if !item.isEmpty() {
				return false
			}
		}
	}
	return true
}

func (c *Cond) setNot() {
	c.not = true
	c.setParen()
}

func (c *Cond) setParen() {
	if len(c.items) > 1 && c.hasOr || c.not {
		c.paren = true
		return
	}
	if len(c.items) == 1 {
		if c.hasExpr {
			c.paren = true
			return
		}
		c.items[0].setParen()
	}
}

func (c *Cond) add(item condItem) *Cond {
	if item.isEmpty() {
		return c
	}
	if c.nextNot {
		item.setNot()
		c.nextNot = false
	}
	if c.nextOr {
		item.setOr()
		c.nextOr = false
		c.hasOr = true
	}
	if _, ok := item.(*CondExpr); ok {
		c.hasExpr = true
	}
	if len(c.items) > 0 {
		item.setParen()
		if len(c.items) == 1 {
			c.items[0].setParen()
		}
	}
	c.items = append(c.items, item)
	return c
}

func (c *Cond) Not() *Cond {
	c.nextNot = true
	return c
}

func (c *Cond) Or() *Cond {
	if len(c.items) > 0 {
		c.nextOr = true
	}
	return c
}

func (c *Cond) Group(handler func(c *Cond)) *Cond {
	if handler != nil {
		c2 := newCond(c.ei)
		handler(c2)
		if c2.err != nil {
			c.err = c2.err
		} else {
			c.add(c2)
		}
	}
	return c
}

func (c *Cond) Expr(handler func(c *CondExpr)) *Cond {
	if handler != nil {
		c2 := &CondExpr{}
		handler(c2)
		if c2.err != nil {
			c.err = c2.err
		} else {
			c.add(c2)
		}
	}
	return c
}

func (c *Cond) Eq(column string, arg any) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "=", arg: arg})
}

func (c *Cond) Ne(column string, arg any) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "<>", arg: arg})
}

func (c *Cond) Gt(column string, arg any) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: ">", arg: arg})
}

func (c *Cond) Lt(column string, arg any) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "<", arg: arg})
}

func (c *Cond) Ge(column string, arg any) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: ">=", arg: arg})
}

func (c *Cond) Le(column string, arg any) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "<=", arg: arg})
}

func (c *Cond) Like(column string, str string) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "LIKE", arg: "%" + str + "%"})
}

func (c *Cond) LikeLeft(column string, str string) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "LIKE", arg: str + "%"})
}

func (c *Cond) LikeRight(column string, str string) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "LIKE", arg: "%" + str})
}

func (c *Cond) LikePattern(column string, pattern string) *Cond {
	return c.add(&condBinOp{column: c.ei.convertColumnAlias(column), op: "LIKE", arg: pattern})
}

func (c *Cond) In[T any](column string, args []T) *Cond {
	return c.add(&condIn[T]{column: c.ei.convertColumnAlias(column), args: args})
}

func (c *Cond) Between(column string, min, max any) *Cond {
	return c.add(&condBetween{column: c.ei.convertColumnAlias(column), min: min, max: max})
}

func (c *Cond) IsNull(column string) *Cond {
	return c.add(&condIsNull{column: c.ei.convertColumnAlias(column)})
}

func (c *Cond) IsNotNull(column string) *Cond {
	return c.add(&condIsNotNull{column: c.ei.convertColumnAlias(column)})
}

func (c *Cond) Error(err error) {
	c.err = err
}

func newCond(ei *entityInfo) *Cond {
	return &Cond{ei: ei}
}

type condItem interface {
	sqlWriter
	isEmpty() bool
	isOr() bool
	setNot()
	setOr()
	setParen()
}

type condBase struct {
	ei    *entityInfo
	or    bool
	not   bool
	paren bool
}

func (c *condBase) isEmpty() bool {
	return false
}

func (c *condBase) isOr() bool {
	return c.or
}

func (c *condBase) setNot() {
	c.not = true
}

func (c *condBase) setOr() {
	c.or = true
}

func (c *condBase) setParen() {}

func (c *condBase) writeWrap(b *SQLBuilder, write func()) {
	if c.not {
		b.Text("NOT ")
	}
	if c.paren {
		b.Text("(")
	}
	write()
	if c.paren {
		b.Text(")")
	}
}

type condBinOp struct {
	condBase
	column string
	op     string
	arg    any
}

func (c *condBinOp) writeSQL(b *SQLBuilder) {
	c.writeWrap(b, func() {
		b.Quote(c.column).Text(" ").Text(c.op).Text(" ").Arg(c.arg)
	})
}

type condIn[T any] struct {
	condBase
	column string
	args   []T
}

func (c *condIn[T]) writeSQL(b *SQLBuilder) {
	c.writeWrap(b, func() {
		b.Quote(c.column).Text(" IN(")
		for i := 0; i < len(c.args); i++ {
			if i != 0 {
				b.Text(", ")
			}
			b.Arg(c.args[i])
		}
		b.Text(")")
	})
}

type condBetween struct {
	condBase
	column   string
	min, max any
}

func (c *condBetween) writeSQL(b *SQLBuilder) {
	c.writeWrap(b, func() {
		b.Quote(c.column).Text(" BETWEEN ").Arg(c.min).Text(" AND ").Arg(c.max)
	})
}

type condIsNull struct {
	condBase
	column string
}

func (c *condIsNull) writeSQL(b *SQLBuilder) {
	c.writeWrap(b, func() {
		b.Quote(c.column).Text(" IS NULL")
	})
}

type condIsNotNull struct {
	condBase
	column string
}

func (c condIsNotNull) writeSQL(b *SQLBuilder) {
	c.writeWrap(b, func() {
		b.Quote(c.column).Text(" IS NOT NULL")
	})
}

type CondExpr struct {
	condBase
	expr Expr
	err  error
}

func (c *CondExpr) isEmpty() bool {
	return len(c.expr.items) == 0
}

func (c *CondExpr) setNot() {
	c.condBase.setNot()
	c.setParen()
}

func (c *CondExpr) setParen() {
	if !c.isEmpty() {
		c.paren = true
	}
}

func (c *CondExpr) writeSQL(b *SQLBuilder) {
	c.writeWrap(b, func() {
		c.expr.writeSQL(b)
	})
}

func (c *CondExpr) Text(str string) *CondExpr {
	c.expr.Text(str)
	return c
}

func (c *CondExpr) Arg(a any) *CondExpr {
	c.expr.Arg(a)
	return c
}

func (c *CondExpr) Error(err error) {
	c.err = err
}
