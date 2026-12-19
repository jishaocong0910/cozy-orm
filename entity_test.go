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
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetEntity(t *testing.T) {
	r := require.New(t)
	{
		ei, err := newEntityInfo(reflect.TypeFor[int](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, nil)
		r.Nil(ei)
		r.EqualError(err, "not a valid entity type")
	}
	{
		ei, err := newEntityInfo(reflect.TypeFor[User](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, ColumnPolicyConfigs{
			NewColumnPolicyConfig("create_at").UseCreateTime(),
			NewColumnPolicyConfig("update_at").UseUpdateTime(),
			NewColumnPolicyConfig("version").UseRowVersion(),
			NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
		})
		r.NoError(err)
		r.Equal("user", ei.table)
		r.Equal([]string{"id", "name", "phone", "email", "avatar_url", "status", "level", "properties", "category", "tags", "attributes",
			"gender", "uuid", "create_at", "update_at", "version", "deleted"}, ei.columns)
		r.Equal(map[string]fieldInfo{"id": {0, "Id"}, "name": {1, "Name"}, "phone": {4, "Phone"}, "email": {5, "Email"},
			"avatar_url": {6, "AvatarUrl"}, "status": {7, "Status"}, "level": {8, "Level"}, "properties": {9, "Properties"},
			"category": {10, "Category"}, "tags": {11, "Tags"}, "attributes": {12, "Attributes"}, "gender": {13, "Gender"},
			"uuid": {14, "Uuid"}, "create_at": {15, "CreateAt"}, "update_at": {16, "UpdateAt"}, "version": {17, "Version"},
			"deleted": {18, "Deleted"}},
			ei.columnToFieldInfoMap)
		r.Equal([]string{"id"}, ei.pkColumns)
		r.Equal([]string{"id"}, ei.autoColumns)
		r.Equal(int64(1), ei.identityInfo.autoStep)
		r.NotNil(ei.identityInfo.identityConverter)

		r.Nil(ei.insertPolicy.ignoredColumnSet)
		r.Equal(newSet[string]("create_at", "update_at", "version"), ei.insertPolicy.reusedColumnSet)
		r.Nil(ei.insertPolicy.forceColumnSet)
		r.Equal(newSet[string]("create_at", "update_at", "version"), ei.insertPolicy.defaultColumnSet)
		checkMapKeys(r, []string{"create_at", "update_at", "version"}, ei.insertPolicy.assignedValueMap)
		r.False(ei.insertPolicy.assignedValueMap["create_at"].isText)
		r.NotNil(ei.insertPolicy.assignedValueMap["create_at"].valueHandler)
		r.Nil(ei.insertPolicy.assignedValueMap["create_at"].textHandler)
		r.False(ei.insertPolicy.assignedValueMap["update_at"].isText)
		r.NotNil(ei.insertPolicy.assignedValueMap["update_at"].valueHandler)
		r.Nil(ei.insertPolicy.assignedValueMap["update_at"].textHandler)

		r.Equal(newSet[string]("create_at", "id"), ei.updatePolicy.ignoredColumnSet)
		r.Equal(newSet[string]("update_at", "version"), ei.updatePolicy.reusedColumnSet)
		r.Equal(newSet[string]("update_at", "version"), ei.updatePolicy.forceColumnSet)
		r.Nil(ei.updatePolicy.defaultColumnSet)
		checkMapKeys(r, []string{"update_at", "version"}, ei.updatePolicy.assignedValueMap)
		r.False(ei.updatePolicy.assignedValueMap["update_at"].isText)
		r.NotNil(ei.updatePolicy.assignedValueMap["update_at"].valueHandler)
		r.Nil(ei.updatePolicy.assignedValueMap["update_at"].textHandler)
		r.True(ei.updatePolicy.assignedValueMap["version"].isText)
		r.Nil(ei.updatePolicy.assignedValueMap["version"].valueHandler)
		r.NotNil(ei.updatePolicy.assignedValueMap["version"].textHandler)

		r.Equal(deleteSoftlyMode_.assignedPk, ei.deleteSoftlyPolicy.mode)
		r.Equal("deleted", ei.deleteSoftlyPolicy.deletedColumn)
		r.Equal("id", ei.deleteSoftlyPolicy.pkColumn)
		r.Equal(0, ei.deleteSoftlyPolicy.normalValue)
	}
	{
		type SampleIgnoreField struct {
			Field *string
		}
		type SampleEntity struct {
			Id *string `orm:"column=id;auto=2"`

			SampleIgnoreField                                // ignore
			ignoreUnexported              *string            `orm:"column=ignore1"`
			IgnoreNotPointer              string             `orm:"column=ignore2"`
			IgnoreNotBaseType             *any               `orm:"column=ignore3"`
			IgnoreNotBaseTypeElem         []any              `orm:"column=ignore4"`
			IgnoreInvalidImplementConvert *SampleIgnoreField `orm:"column=ignore5"`
		}
		ei, err := newEntityInfo(reflect.TypeFor[SampleEntity](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, nil)
		r.NoError(err)
		r.Equal("sample_entity", ei.table)
		r.Equal([]string{"id"}, ei.columns)
		r.Len(ei.columnToFieldInfoMap, 1)
		r.Equal(map[string]fieldInfo{"id": {0, "Id"}}, ei.columnToFieldInfoMap)
		r.Empty(ei.pkColumns)
		r.Equal([]string{"id"}, ei.autoColumns)
		r.Equal(int64(2), ei.identityInfo.autoStep)
		r.NotNil(ei.identityInfo.identityConverter)
	}
	{
		type SampleEntity struct {
			_ struct{} `orm:"table=sample"`
		}
		ei, err := newEntityInfo(reflect.TypeFor[SampleEntity](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, nil)
		r.NoError(err)
		r.Equal("sample", ei.table)
	}
	{
		type SampleEntity struct {
			Id1  *string `orm:"pk;auto"`
			Id2  *string `orm:"pk;auto"`
			Name *string `orm:"column=name"`
		}
		ei, err := newEntityInfo(reflect.TypeFor[SampleEntity](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, nil)
		r.NoError(err)
		r.Equal("sample_entity", ei.table)
		r.Equal([]string{"id1", "id2", "name"}, ei.columns)
		r.Equal(map[string]fieldInfo{"id1": {0, "Id1"}, "id2": {1, "Id2"}, "name": {2, "Name"}}, ei.columnToFieldInfoMap)
		r.Equal([]string{"id1", "id2"}, ei.pkColumns)
		r.Equal([]string{"id1", "id2"}, ei.autoColumns)
		r.Nil(ei.identityInfo)
	}
	{
		c1 := NewColumnPolicyConfig("name").ForTable("product").OnInsert().Value(false, false, func(context.Context) any { return nil })
		c2 := NewColumnPolicyConfig("field").OnInsert().Value(false, false, func(context.Context) any { return nil })
		c3 := NewColumnPolicyConfig("name").ForTable("user").OnInsert().Value(false, false, func(context.Context) any { return nil }).
			OnUpdate().Value(false, false, func(context.Context) any { return nil })
		c4 := NewColumnPolicyConfig("name").OnInsert().Value(false, false, func(context.Context) any { return nil }).
			OnUpdate().Value(false, false, func(context.Context) any { return nil })
		c5 := NewColumnPolicyConfig("level").ForTable("user").OnInsert().Value(false, false, func(context.Context) any { return nil }).
			OnUpdate().Value(false, false, func(context.Context) any { return nil })
		c6 := NewColumnPolicyConfig("level").ForTable("user").OnInsert().Value(false, false, func(context.Context) any { return nil }).
			OnUpdate().Value(false, false, func(context.Context) any { return nil })
		c7 := NewColumnPolicyConfig("create_at").OnInsert().Value(false, false, func(context.Context) any { return nil }).
			OnUpdate().Value(false, false, func(context.Context) any { return nil })
		c8 := NewColumnPolicyConfig("update").IgnoreTable("user").OnInsert().Value(false, false, func(context.Context) any { return nil }).
			OnUpdate().Value(false, false, func(context.Context) any { return nil })
		ei, err := newEntityInfo(reflect.TypeFor[User](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, ColumnPolicyConfigs{c1, c2, c3, c4, c5, c6, c7, c8})
		r.NoError(err)
		checkEqualFunc(r, c3.onInsert.valueHandler, ei.insertPolicy.assignedValueMap["name"].valueHandler)
		checkEqualFunc(r, c3.onUpdate.valueHandler, ei.updatePolicy.assignedValueMap["name"].valueHandler)
		checkEqualFunc(r, c6.onInsert.valueHandler, ei.insertPolicy.assignedValueMap["level"].valueHandler)
		checkEqualFunc(r, c6.onUpdate.valueHandler, ei.updatePolicy.assignedValueMap["level"].valueHandler)
		checkEqualFunc(r, c7.onInsert.valueHandler, ei.insertPolicy.assignedValueMap["create_at"].valueHandler)
		checkEqualFunc(r, c7.onUpdate.valueHandler, ei.updatePolicy.assignedValueMap["create_at"].valueHandler)
		checkNoKey(r, "update_at", ei.insertPolicy.assignedValueMap)
		checkNoKey(r, "update_at", ei.updatePolicy.assignedValueMap)
	}
	{
		c1 := NewColumnPolicyConfig("deleted").ForTable("user").OnDeleteSoftly().AssignedNullMode(0)
		c2 := NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0)
		ei, err := newEntityInfo(reflect.TypeFor[User](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, ColumnPolicyConfigs{c1, c2})
		r.NoError(err)
		r.Equal(deleteSoftlyMode_.assignedNull, ei.deleteSoftlyPolicy.mode)

		c1 = NewColumnPolicyConfig("deleted").ForTable("user").OnDeleteSoftly().AssignedNullMode(0)
		c2 = NewColumnPolicyConfig("deleted").ForTable("user").OnDeleteSoftly().AssignedPkMode(0)
		ei, err = newEntityInfo(reflect.TypeFor[User](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, ColumnPolicyConfigs{c1, c2})
		r.NoError(err)
		r.Equal(deleteSoftlyMode_.assignedPk, ei.deleteSoftlyPolicy.mode)
	}
	{
		type SampleEntity struct {
			Id1  *string `orm:"auto"`
			Id2  *string `orm:"auto"`
			Name *string `orm:"column=name"`
		}
		ei, err := newEntityInfo(reflect.TypeFor[SampleEntity](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, ColumnPolicyConfigs{
			NewColumnPolicyConfig("id2").OnInsert().Value(false, false, func(ctx context.Context) any {
				return nil
			}),
		})
		r.NoError(err)
		r.Equal([]string{"id1", "id2"}, ei.autoColumns)
		r.Equal([]string{"id1"}, ei.insertAutoColumns)
	}
}

func TestEntity_getOnDemandColumnSet(t *testing.T) {
	r := require.New(t)
	ei, err := newEntityInfo(reflect.TypeFor[User](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, nil)
	r.NoError(err)
	{
		type SampleDemandAnon struct {
			CreateAt *time.Time
			UpdateAt *time.Time
			Version  *int64
			Deleted  *int64
		}
		type SampleDemand struct {
			SampleDemandAnon
			Name  string
			Phone string
			Email string
			level string
			Field string
		}
		r.Nil(ei._getDemandColumnSet(nil))
		r.Nil(ei._getDemandColumnSet(&Demand{}))
		r.Nil(ei._getDemandColumnSet(DemandFor[string]()))
		r.Equal(newSet("name", "phone", "email", "level"), ei._getDemandColumnSet(DemandFor[UserSimple]()))
		r.NotNil(ei._getDemandColumnSet(DemandFor[SampleDemand]()))
		r.Equal(newSet("name", "phone", "email"), ei._getDemandColumnSet(DemandFor[SampleDemand]()))
	}
}

func TestEntity_getColumns(t *testing.T) {
	r := require.New(t)
	ei, err := newEntityInfo(reflect.TypeFor[User](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, nil)
	r.NoError(err)
	{
		columns := ei.getColumns(&User{
			Id:      new(int64(1)),
			Name:    new("name"),
			Phone:   new("phone"),
			Email:   new("email"),
			Deleted: new(int64(1)),
		}, nil, newSet("status", "level"), newSet("name", "level"))
		r.Equal([]string{"id", "phone", "email", "status", "deleted"}, columns)
	}
	{
		columns := ei.getColumns(nil, DemandFor[UserSimple](), newSet("status", "tags"), newSet("tags", "level"))
		r.Equal([]string{"name", "phone", "email", "status"}, columns)
	}
	{
		columns := ei.getColumns(nil, DemandFor[int](), newSet("status", "tags"), newSet("tags", "level"))
		r.Equal([]string{"status"}, columns)
	}
}

func TestEntity_getValueMap(t *testing.T) {
	r := require.New(t)
	ei, err := newEntityInfo(reflect.TypeFor[User](), defaultNameMapper, defaultNameMapper, GetGeneratedKeyMode_.FirstInsertId, nil)
	r.NoError(err)
	{
		valueMap := ei.getValueMap(&User{Name: new("name"), Status: new(UserStatus(1))}, []string{"name", "status", "level"})
		r.Equal(map[string]any{
			"name":   new("name"),
			"status": new(UserStatus(1)),
		}, valueMap)
	}
	{
		valueMap := ei.getValueMap(nil, []string{"name", "status", "level"})
		r.Empty(valueMap)
	}
	{
		valueMap := ei.getValueMap((*User)(nil), []string{"name", "status", "level"})
		r.Empty(valueMap)
	}
}

func TestIdentityConverter(t *testing.T) {
	r := require.New(t)
	id := int64(123)
	r.Equal(123, convertId[*int](id))
	r.Equal(int8(123), convertId[*int8](id))
	r.Equal(int16(123), convertId[*int16](id))
	r.Equal(int32(123), convertId[*int32](id))
	r.Equal(int64(123), convertId[*int64](id))
	r.Equal(uint(123), convertId[*uint](id))
	r.Equal(uint8(123), convertId[*uint8](id))
	r.Equal(uint16(123), convertId[*uint16](id))
	r.Equal(uint32(123), convertId[*uint32](id))
	r.Equal(uint64(123), convertId[*uint64](id))
	r.Equal(float32(123), convertId[*float32](id))
	r.Equal(float64(123), convertId[*float64](id))
	r.Equal("123", convertId[*string](id))
}
