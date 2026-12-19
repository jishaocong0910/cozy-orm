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
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.Find[int](nil).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("test must", func() {
			db.Find[User](nil).Must().Cond(func(c *Cond) {
				c.Error(errors.New("test must"))
			}).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.FindOne[User](nil).Cond(func(c *Cond) {
			c.Error(errors.New("cond error"))
		}).Do()
		r.Error(err, "cond error")
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.FindOne[User](nil).OrderBy(func(c *OrderBy) {
			c.Error(errors.New("order by error"))
		}).Do()
		r.Error(err, "order by error")
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, logger, mock := MockDBAndLogger(r, &Config{IdentifierDelimiter: IdentifierDelimiter_.Backtick, PageMode: PageMode_.LimitOffset})
		mock.ExpectPrepare("SELECT `id`, `name`, `phone`, `email`, `level`, `version` FROM `user` WHERE `level` = ? ORDER BY `id` DESC, `name` ASC LIMIT 1 OFFSET 10 FOR UPDATE").ExpectQuery().WithArgs(1).
			WillReturnRows(mock.NewRows([]string{"id", "name"}).AddRow(9, "abc").AddRow(10, "efg"))
		users, err := db.Find[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").Select("id", "Version").OnDemand(DemandFor[UserSimple]()).
			Cond(func(c *Cond) {
				c.Eq("Level", 1)
			}).
			OrderBy(func(o *OrderBy) {
				o.Desc("id").Asc("Name")
			}).Page(10, 1).LastClause("FOR UPDATE").Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(9), *users[0].Id)
		r.Equal("abc", *users[0].Name)
		r.Equal(int64(10), *users[1].Id)
		r.Equal("efg", *users[1].Name)
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		db, mock := MockDB(r, &Config{
			IdentifierDelimiter: IdentifierDelimiter_.Backtick,
			PageMode:            PageMode_.OffsetFetch,
		})
		mock.ExpectPrepare("SELECT `id`, `name` FROM `user` OFFSET 10 ROWS FETCH NEXT 1 ROWS ONLY").
			ExpectQuery().WillReturnRows(mock.NewRows([]string{"id", "name"}).AddRow(9, "abc"))
		_, err := db.Find[User](nil).Select("id", "name").Page(10, 1).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		db, mock := MockDB(r, &Config{
			IdentifierDelimiter: IdentifierDelimiter_.Backtick,
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
		})
		mock.ExpectPrepare("SELECT `id`, `name` FROM `user` WHERE `level` = ? AND `deleted` = ?").ExpectQuery().WithArgs(1, 0).
			WillReturnRows(mock.NewRows([]string{}))
		_, err := db.Find[User](nil).Select("id", "name").Cond(func(c *Cond) {
			c.Eq("level", 1)
		}).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())

		mock.ExpectPrepare("SELECT `id`, `name` FROM `user` WHERE `level` = ?").ExpectQuery().WithArgs(1).
			WillReturnRows(mock.NewRows([]string{}))
		_, err = db.Find[User](nil).Select("id", "name").Cond(func(c *Cond) {
			c.Eq("level", 1)
		}).IncludeDeleted().Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
}

func TestFindOne(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.FindOne[int](nil).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("test must", func() {
			db.FindOne[User](nil).Must().Cond(func(c *Cond) {
				c.Error(errors.New("test must"))
			}).Do()
		})
	}
	{
		db, mock := MockDB(r, nil)
		mock.ExpectPrepare("SELECT `id`, `name`, `phone`, `email`, `avatar_url`, `status`, `level`, `properties`, `category`, " +
			"`tags`, `attributes`, `gender`, `uuid`, `create_at`, `update_at`, `version`, `deleted` FROM `user`").ExpectQuery().
			WillReturnRows(mock.NewRows([]string{}).AddRow().AddRow())
		_, err := db.FindOne[User](nil).Do()
		r.Error(err, "return more than one row")
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, logger, mock := MockDBAndLogger(r, &Config{PageMode: PageMode_.LimitOffset})
		mock.ExpectPrepare("SELECT `id`, `name`, `phone`, `email`, `level`, `version` FROM `user` " +
			"WHERE `level` = ? ORDER BY `id` DESC, `name` ASC  LIMIT 1 OFFSET 10 FOR UPDATE").ExpectQuery().WithArgs(1).
			WillReturnRows(mock.NewRows([]string{"id", "name"}).AddRow(9, "abc").AddRow(10, "efg"))
		user, err := db.FindOne[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").Lenient().Select("id", "version").
			OnDemand(DemandFor[UserSimple]()).Cond(func(c *Cond) {
			c.Eq("level", 1)
		}).OrderBy(func(o *OrderBy) {
			o.Desc("id").Asc("name")
		}).Page(10, 1).LastClause("FOR UPDATE").Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(9), *user.Id)
		r.Equal("abc", *user.Name)
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
		})

		mock.ExpectPrepare("SELECT `id`, `name` FROM `user` WHERE `level` = ? AND `deleted` = ?").ExpectQuery().WithArgs(1, 0).
			WillReturnRows(mock.NewRows([]string{}))
		_, err := db.FindOne[User](nil).Select("id", "name").Cond(func(c *Cond) {
			c.Eq("level", 1)
		}).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())

		mock.ExpectPrepare("SELECT `id`, `name` FROM `user` WHERE `deleted` = ?").ExpectQuery().
			WillReturnRows(mock.NewRows([]string{}))
		_, err = db.FindOne[User](nil).Select("id", "name").Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())

		mock.ExpectPrepare("SELECT `id`, `name` FROM `user` WHERE `level` = ?").ExpectQuery().WithArgs(1).
			WillReturnRows(mock.NewRows([]string{}))
		_, err = db.FindOne[User](nil).Select("id", "name").Cond(func(c *Cond) {
			c.Eq("level", 1)
		}).IncludeDeleted().Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
}

func TestInsert_doDefault(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.Insert[int](nil).Entities(new(1)).Do()
		})
	}
	{
		db, mock := MockDB(r, nil)
		mock.ExpectPrepare("INSERT INTO `user`(`name`) VALUES(?)").ExpectExec().WillReturnError(errors.New("test must"))
		r.PanicsWithError("test must", func() {
			db.Insert[User](nil).Must().Entities(&User{Name: new("name")}).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		affected, err := db.Insert[User](nil).Do()
		r.Equal(int64(0), affected)
		r.NoError(err)
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, logger, mock := MockDBAndLogger(r, nil)
		mock.ExpectPrepare("INSERT INTO `user`(`name`, `status`) VALUES(?, NULL)").ExpectExec().WithArgs("abc").WillReturnResult(sqlmock.NewResult(1, 1))
		affected, err := db.Insert[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").Entities(&User{Name: new("abc")}).Required("Status").Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(1), affected)
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		ctx := context.WithValue(context.Background(), "status", 4)
		db, logger, mock := MockDBAndLogger(r, &Config{
			GetGeneratedKeyMode: GetGeneratedKeyMode_.FirstInsertId,
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("create_at").UseCreateTime(),
				NewColumnPolicyConfig("update_at").UseUpdateTime(),
				NewColumnPolicyConfig("version").UseRowVersion(),
				NewColumnPolicyConfig("status").OnInsert().Value(false, true, func(ctx context.Context) any {
					if s, ok := ctx.Value("status").(int); ok {
						return s
					}
					return 1
				}),
				NewColumnPolicyConfig("level").OnInsert().Text(true, true, func(ctx context.Context) string {
					return "1"
				}),
			},
		})
		mock.ExpectPrepare("INSERT INTO `user`(`name`, `status`, `level`, `create_at`, `update_at`, `version`) VALUES(?, ?, 1, ?, ?, ?), (?, ?, 1, ?, ?, ?)").ExpectExec().
			WillReturnResult(sqlmock.NewResult(1, 2)).
			WithArgs("name1", 2, AnyTime{}, AnyTime{}, 1, "name2", 4, AnyTime{}, AnyTime{}, 1)

		_, err := db.Insert[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").
			Entities(&User{Name: new("name1"), Status: new(UserStatus(2))}, &User{Name: new("name2")}).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		type SampleEntity struct {
			Id   *int64 `orm:"pk"`
			Name *string
		}
		rawDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
		r.NoError(err)
		defer rawDB.Close()
		mock.ExpectQuery("SELECT VERSION FROM PRODUCT_COMPONENT_VERSION").
			WillReturnRows(sqlmock.NewRows([]string{"VERSION"}).AddRow("19.0.0.0.0"))
		db := Config{RawDB: rawDB, DBType: DBType_.Oracle}.Build()
		r.True(db.insertAllMode)

		mock.ExpectPrepare(`INSERT ALL INTO "SAMPLE_ENTITY"("id", "name") VALUES(:1, :2) INTO "SAMPLE_ENTITY"("id", "name") VALUES(:3, :4) SELECT 1 FROM DUAL`).
			ExpectExec().WithArgs(1, "name1", 2, "name2").
			WillReturnResult(sqlmock.NewResult(0, 2))
		affected, err := db.Insert[SampleEntity](nil).Entities(
			&SampleEntity{Id: new(int64(1)), Name: new("name1")},
			&SampleEntity{Id: new(int64(2)), Name: new("name2")},
		).Do()
		r.NoError(err)
		r.Equal(int64(2), affected)
		r.NoError(mock.ExpectationsWereMet())
	}
}

func TestInsert_OnInsertValue_PopulateEntity(t *testing.T) {
	r := require.New(t)
	{
		type SampleEntity struct {
			_       struct{} `orm:"table=sample"`
			Field1  *int
			Field2  *int
			Field3  *int
			Field4  *int
			Field5  []byte
			Field6  *int
			Field7  *string
			Field8  *int64
			Field9  *uint64
			Field10 *float64
			Field11 *ConvInt
			Field12 ConvSlice
			Field13 MyBytes
			Field14 *MyArray
		}
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("field1").OnInsert().Value(true, false, func(ctx context.Context) any {
					return nil
				}),
				NewColumnPolicyConfig("field2").OnInsert().Value(true, false, func(ctx context.Context) any {
					return (*ConvInt)(nil)

				}),
				NewColumnPolicyConfig("field3").OnInsert().Value(true, false, func(ctx context.Context) any {
					return (*string)(nil)
				}),
				NewColumnPolicyConfig("field4").OnInsert().Value(true, false, func(ctx context.Context) any {
					return ([]string)(nil)
				}),
				NewColumnPolicyConfig("field5").OnInsert().Value(false, false, func(ctx context.Context) any {
					return []byte{5}
				}),
				NewColumnPolicyConfig("field6").OnInsert().Value(false, false, func(ctx context.Context) any {
					return new(6)
				}),
				NewColumnPolicyConfig("field7").OnInsert().Value(false, false, func(ctx context.Context) any {
					return new(MyString("7"))
				}),
				NewColumnPolicyConfig("field8").OnInsert().Value(false, false, func(ctx context.Context) any {
					return new(int32(8))
				}),
				NewColumnPolicyConfig("field9").OnInsert().Value(false, false, func(ctx context.Context) any {
					return new(uint32(9))
				}),
				NewColumnPolicyConfig("field10").OnInsert().Value(false, false, func(ctx context.Context) any {
					return new(float32(10))
				}),
				NewColumnPolicyConfig("field11").OnInsert().Value(false, false, func(ctx context.Context) any {
					return 11
				}),
				NewColumnPolicyConfig("field12").OnInsert().Value(false, false, func(ctx context.Context) any {
					return 12
				}),
				NewColumnPolicyConfig("field13").OnInsert().Value(false, false, func(ctx context.Context) any {
					return []byte{13}
				}),
				NewColumnPolicyConfig("field14").OnInsert().Value(false, false, func(ctx context.Context) any {
					return [16]byte{14}
				}),
			},
		})
		sample := &SampleEntity{Field1: new(1), Field2: new(2), Field3: new(3), Field4: new(4)}

		mock.ExpectPrepare("INSERT INTO `sample`(`field1`, `field2`, `field3`, `field4`, `field5`, `field6`, `field7`, `field8`, `field9`, `field10`, `field11`, `field12`, `field13`, `field14`)"+
			" VALUES(NULL, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)").ExpectExec().
			WithArgs(nil, nil, nil, []byte{5}, 6, "7", 8, 9, 10.0, 11, 12, []byte{13}, [16]byte{14}).
			WillReturnResult(sqlmock.NewResult(0, 1))
		_, err := db.Insert[SampleEntity](nil).Entities(sample).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(1, *sample.Field1)
		r.Equal(2, *sample.Field2)
		r.Equal(3, *sample.Field3)
		r.Equal(4, *sample.Field4)
		r.Equal([]byte{5}, sample.Field5)
		r.Equal(6, *sample.Field6)
		r.Equal("7", *sample.Field7)
		r.Equal(int64(8), *sample.Field8)
		r.Equal(uint64(9), *sample.Field9)
		r.Equal(10.0, *sample.Field10)
		r.Nil(sample.Field11)
		r.Nil(sample.Field12)
		r.Equal(MyBytes{13}, sample.Field13)
		r.Equal(MyArray{14}, *sample.Field14)
	}
}

func TestInsert_doGetIdentity(t *testing.T) {
	r := require.New(t)
	{
		u1 := &User{Name: new("name1")}
		u2 := &User{Name: new("name2")}
		db, mock := MockDB(r, &Config{GetGeneratedKeyMode: GetGeneratedKeyMode_.FirstInsertId})
		mock.ExpectPrepare("INSERT INTO `user`(`name`) VALUES(?), (?)").ExpectExec().WillReturnResult(sqlmock.NewResult(3, 2)).
			WithArgs("name1", "name2")
		_, err := db.Insert[User](nil).Entities(u1, u2).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(3), *u1.Id)
		r.Equal(int64(4), *u2.Id)
	}
	{
		u1 := &User{Name: new("name1")}
		u2 := &User{Name: new("name2")}
		db, mock := MockDB(r, &Config{GetGeneratedKeyMode: GetGeneratedKeyMode_.LastInsertId})
		mock.ExpectPrepare("INSERT INTO `user`(`name`) VALUES(?), (?)").ExpectExec().WillReturnResult(sqlmock.NewResult(3, 2)).
			WithArgs("name1", "name2")
		_, err := db.Insert[User](nil).Entities(u1, u2).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(2), *u1.Id)
		r.Equal(int64(3), *u2.Id)
	}
}

func TestInsert_doInsertReturning(t *testing.T) {
	r := require.New(t)
	{
		u1 := &User{Name: new("name1")}
		u2 := &User{Name: new("name2")}
		db, mock := MockDB(r, &Config{DBType: DBType_.PostgreSQL})
		mock.ExpectPrepare("INSERT INTO \"user\"(\"name\") VALUES($1), ($2) RETURNING \"id\"").ExpectQuery().
			WithArgs("name1", "name2").WillReturnRows(mock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
		_, err := db.Insert[User](nil).Entities(u1, u2).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(1), *u1.Id)
		r.Equal(int64(2), *u2.Id)
	}
}

func TestInsert_doSQLServer(t *testing.T) {
	r := require.New(t)
	{
		u1 := &User{Name: new("name1")}
		u2 := &User{Name: new("name2")}
		db, mock := MockDB(r, &Config{DBType: DBType_.SQLServer})
		mock.ExpectPrepare("INSERT INTO [user]([name]) OUTPUT INSERTED.[id] VALUES(:1), (:2)").ExpectQuery().
			WithArgs("name1", "name2").WillReturnRows(mock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
		_, err := db.Insert[User](nil).Entities(u1, u2).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(1), *u1.Id)
		r.Equal(int64(2), *u2.Id)
	}
}

func TestInsert_doOracle(t *testing.T) {
	r := require.New(t)
	{
		db := Config{
			DBType: DBType_.Oracle,
		}.Build()
		users := make([]*User, 0, 1001)
		for range 1001 {
			users = append(users, &User{})
		}
		_, err := db.Insert[User](nil).Entities(users...).Do()
		r.EqualError(err, "entity count cannot exceed 1000 in Oracle")
	}
	{
		type SampleEntity struct {
			Id1  *string `orm:"pk;auto"`
			Id2  *string `orm:"pk;auto"`
			Name *string `orm:"column=name"`
		}
		u := &SampleEntity{Name: new("john")}
		db, mock := MockDB(r, &Config{DBType: DBType_.Oracle})
		mock.ExpectPrepare("INSERT INTO \"SAMPLE_ENTITY\"(\"name\") VALUES(:1)").ExpectExec().
			WithArgs("john").WillReturnResult(sqlmock.NewResult(0, 1))

		_, err := db.Insert[SampleEntity](nil).Entities(u).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		users := []*User{{Id: new(int64(1)), Name: new("john")}, {Name: new("alex")}}
		db := Config{
			DBType: DBType_.Oracle,
		}.Build()
		db, mock := MockDB(r, &Config{DBType: DBType_.Oracle})
		mock.ExpectPrepare("INSERT INTO \"USER\"(\"id\", \"name\") VALUES(:1, :2), (NULL, :3)").ExpectExec().
			WithArgs(1, "john", "alex").WillReturnResult(sqlmock.NewResult(0, 1))

		_, err := db.Insert[User](nil).Entities(users...).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		db := Config{
			DBType: DBType_.Oracle,
		}.Build()
		u := &User{Name: new("name")}
		outArg := OutArg{MockValue: int64(20)}
		db, mock := MockDB(r, &Config{DBType: DBType_.Oracle})
		mock.ExpectPrepare("INSERT INTO \"USER\"(\"name\") VALUES(:1) RETURNING \"id\" INTO :out_id").ExpectExec().
			WithArgs("name", outArg).WillReturnResult(sqlmock.NewResult(0, 1))

		_, err := db.Insert[User](nil).Entities(u).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(20), *u.Id)
	}
	{
		db := Config{
			DBType: DBType_.Oracle,
		}.Build()
		u1 := &User{Name: new("name1")}
		u2 := &User{Name: new("name2")}
		outArg := OutArg{MockValue: ",1,2"}
		db, mock := MockDB(r, &Config{DBType: DBType_.Oracle})
		mock.ExpectPrepare("DECLARE l_id NUMBER; l_results VARCHAR2(32767) := '';"+
			" BEGIN SAVEPOINT insert_sp;"+
			" INSERT INTO \"USER\"(\"name\") VALUES(:1) RETURNING \"id\" INTO l_id; l_results := l_results || ',' || TO_CHAR(l_id);"+
			" INSERT INTO \"USER\"(\"name\") VALUES(:2) RETURNING \"id\" INTO l_id; l_results := l_results || ',' || TO_CHAR(l_id);"+
			" :out_results := l_results; EXCEPTION WHEN OTHERS THEN ROLLBACK TO insert_sp; RAISE; END;").ExpectExec().
			WithArgs("name1", "name2", outArg).WillReturnResult(sqlmock.NewResult(0, 1))

		_, err := db.Insert[User](nil).Entities(u1, u2).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(1), *u1.Id)
		r.Equal(int64(2), *u2.Id)
	}
}

func TestUpdate(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.Update[int](nil).Entity(new(1)).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("test must", func() {
			db.Update[User](nil).Must().Entity(&User{Id: new(int64(1)), Name: new("name")}).
				Cond(func(c *Cond) {
					c.Error(errors.New("test must"))
				}).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.Update[User](nil).Entity(&User{Phone: new("123")}).Cond(func(c *Cond) {
			c.Error(errors.New("cond error"))
		}).Do()
		r.EqualError(err, "cond error")
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.Update[User](nil).Entity(&User{Phone: new("123")}).Assignment(func(a *Assignment) {
			a.Error(errors.New("assignment error"))
		}).Do()
		r.EqualError(err, "assignment error")
	}
	{
		db, mock := MockDB(r, nil)
		affected, err := db.Update[User](nil).Entity(&User{Phone: new("123")}).Do()
		r.Equal(int64(0), affected)
		r.EqualError(err, "full table modification blocked")

		mock.ExpectPrepare("UPDATE `user` SET `phone` = ?").ExpectExec().WithArgs("123").
			WillReturnResult(sqlmock.NewResult(0, 1))
		affected, err = db.Update[User](nil).Entity(&User{Phone: new("123")}).SkipSafety().Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		db, _ := MockDB(r, nil)
		affected, err := db.Update[User](nil).Do()
		r.Equal(int64(0), affected)
		r.NoError(err)
	}
	{
		db, _ := MockDB(r, nil)
		affected, err := db.Update[User](nil).Entity(&User{}).Do()
		r.Equal(int64(0), affected)
		r.NoError(err)
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, logger, mock := MockDBAndLogger(r, nil)
		mock.ExpectPrepare("UPDATE `user` SET `name` = ? WHERE `id` = ?").
			ExpectExec().WithArgs("abc", 1).WillReturnResult(sqlmock.NewResult(0, 1))
		affected, err := db.Update[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").
			Entity(&User{Id: new(int64(1)), Name: new("abc")}).Do()
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		r.Equal(int64(1), affected)
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, mock := MockDB(r, nil)
		mock.ExpectPrepare("UPDATE `user` SET `name` = ?, `phone` = NULL, `email` = ?, `status` = ?, `level` = level + ?, `properties` = NULL, `tags` = NULL WHERE `id` = ? AND `status` = ?").
			ExpectExec().WithArgs("abc", "bbb@example.com", 2, 3, 1, 4).WillReturnResult(sqlmock.NewResult(0, 1))
		affected, err := db.Update[User](ctx).Entity(&User{Id: new(int64(1)), Name: new("abc"), Email: new("abc@example.com"), Category: &UserCategory{Organization: "none", Class: 1}}).
			OnDemand(DemandFor[UserSimple]()).Required("Properties").Assignment(func(a *Assignment) {
			a.SetValue("Status", UserStatus(2)).SetValue("Tags", "'t1,t2'").
				SetValue("email", "bbb@example.com").
				SetValue("tags", nil).
				SetExpr("level", func(e *Expr) {
					e.Text("level + ").Arg(3)
				})
		}).Cond(func(c *Cond) {
			c.Eq("Status", 4)
		}).Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("create_at").UseCreateTime(),
				NewColumnPolicyConfig("update_at").UseUpdateTime(),
				NewColumnPolicyConfig("version").UseRowVersion(),
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
				NewColumnPolicyConfig("level").OnUpdate().Text(false, true, func(ctx context.Context) string {
					return "1"
				}),
			},
		})

		mock.ExpectPrepare("UPDATE `user` SET `name` = ?, `level` = 1, `update_at` = ?, `version` = version + 1 WHERE `id` = ? AND `deleted` = ?").ExpectExec().
			WithArgs("abc", AnyTime{}, 1, 0).
			WillReturnResult(sqlmock.NewResult(0, 0))
		_, err := db.Update[User](nil).Entity(&User{Name: new("abc")}).Cond(func(c *Cond) {
			c.Eq("id", 1)
		}).Do()
		r.NoError(err)

		mock.ExpectPrepare("UPDATE `user` SET `name` = ?, `level` = 1, `update_at` = ?, `version` = version + 1 WHERE `id` = ?").ExpectExec().
			WithArgs("abc", AnyTime{}, 1).
			WillReturnResult(sqlmock.NewResult(0, 0))
		_, err = db.Update[User](nil).Entity(&User{Id: new(int64(1)), Name: new("abc"), CreateAt: new(time.Now()), Version: new(int64(5))}).
			Required("update_at").IncludeDeleted().Do()
		r.NoError(err)
	}
}

func TestUpdateBatch(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.UpdateBatch[int](nil).Entities(new(1)).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("test must", func() {
			db.UpdateBatch[User](nil).Must().Entities(&User{Id: new(int64(1)), Name: new("name")}).
				Cond(func(c *Cond) {
					c.Error(errors.New("test must"))
				}).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.UpdateBatch[User](nil).Entities(&User{Phone: new("123")}).Cond(func(c *Cond) {
			c.Error(errors.New("cond error"))
		}).Do()
		r.EqualError(err, "cond error")
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.UpdateBatch[User](nil).Entities(&User{Phone: new("123")}).Assignment(func(a *Assignment) {
			a.Error(errors.New("assignment error"))
		}).Do()
		r.EqualError(err, "assignment error")
	}
	{
		type SampleEntity struct {
			Id1  *string `orm:"pk;auto"`
			Id2  *string `orm:"pk;auto"`
			Name *string `orm:"column=name"`
		}
		db, _ := MockDB(r, nil)
		affected, err := db.UpdateBatch[SampleEntity](nil).Entities(&SampleEntity{}, &SampleEntity{}).Do()
		r.Equal(int64(0), affected)
		r.EqualError(err, "\"orm.SampleEntity\" must have exactly one field with the \"pk\" tag")
	}
	{
		db, mock := MockDB(r, nil)
		mock.ExpectPrepare("")
		affected, err := db.UpdateBatch[User](nil).Entities(&User{Name: new("abc")}).Do()
		r.Equal(int64(0), affected)
		r.EqualError(err, "field 'Id' is nil at index 0 of entities")
	}
	{
		db, _ := MockDB(r, nil)
		affected, err := db.UpdateBatch[User](nil).Do()
		r.Equal(int64(0), affected)
		r.NoError(err)
	}
	{
		db, _ := MockDB(r, nil)
		affected, err := db.UpdateBatch[User](nil).Entities(&User{Id: new(int64(1))}, &User{Id: new(int64(2))}).Do()
		r.Equal(int64(0), affected)
		r.NoError(err)
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, logger, mock := MockDBAndLogger(r, nil)
		mock.ExpectPrepare("UPDATE `user` SET `name` = CASE `id` WHEN ? THEN ? WHEN ? THEN ? END, `phone` = NULL, "+
			"`email` = CASE `id` WHEN ? THEN NULL WHEN ? THEN ? END, `status` = ?, `level` = NULL, `properties` = NULL, `tags` = NULL "+
			"WHERE `id` IN(?, ?) AND `level` = ?").ExpectExec().
			WithArgs(1, "a", 2, "b", 1, 2, "email", 2, 1, 2, 5).WillReturnResult(sqlmock.NewResult(1, 1))
		affected, err := db.UpdateBatch[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").OnDemand(DemandFor[UserSimple]()).
			Entities(&User{Id: new(int64(1)), Name: new("a")}, &User{Id: new(int64(2)), Name: new("b"), Email: new("email")}).
			Required("Properties").Assignment(func(a *Assignment) {
			a.SetValue("Status", UserStatus(2)).SetValue("tags", nil)
		}).Cond(func(c *Cond) {
			c.Eq("Level", 5)
		}).Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		emailSuffixNum := 0
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("create_at").UseCreateTime(),
				NewColumnPolicyConfig("update_at").UseUpdateTime(),
				NewColumnPolicyConfig("version").UseRowVersion(),
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
				NewColumnPolicyConfig("status").OnUpdate().Value(false, true, func(ctx context.Context) any {
					return 0
				}),
				NewColumnPolicyConfig("level").OnUpdate().Text(false, true, func(ctx context.Context) string {
					return "1"
				}),
				NewColumnPolicyConfig("email").OnUpdate().Text(true, false, func(ctx context.Context) string {
					emailSuffixNum++
					return "'email" + strconv.Itoa(emailSuffixNum) + "@example.com'"
				}),
				NewColumnPolicyConfig("phone").OnUpdate().Text(false, false, func(ctx context.Context) string {
					return "'unknown'"
				}),
			},
		})
		mock.ExpectPrepare("UPDATE `user` SET `name` = CASE `id` WHEN ? THEN ? WHEN ? THEN ? END,"+
			" `phone` = CASE `id` WHEN ? THEN 'unknown' WHEN ? THEN 'unknown' END,"+
			" `email` = CASE `id` WHEN ? THEN 'email1@example.com' WHEN ? THEN 'email2@example.com' END,"+
			" `status` = CASE `id` WHEN ? THEN ? WHEN ? THEN ? END,"+
			" `level` = CASE `id` WHEN ? THEN ? WHEN ? THEN 1 END,"+
			" `update_at` = ?, `version` = version + 1 WHERE `id` IN(?, ?) AND `level` = ? AND `deleted` = ?").ExpectExec().
			WithArgs(1, "a", 2, "b", 1, 2, 1, 2, 1, 2, 2, 0, 1, 3, 2, AnyTime{}, 1, 2, 5, 0).
			WillReturnResult(sqlmock.NewResult(1, 1))
		affected, err := db.UpdateBatch[User](nil).Entities(&User{Id: new(int64(1)), Name: new("a"), Status: new(UserStatus(2)), Level: new(UserLevel("3"))}, &User{Id: new(int64(2)), Name: new("b")}).
			Cond(func(c *Cond) {
				c.Eq("level", 5)
			}).Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
		})
		mock.ExpectPrepare("UPDATE `user` SET `name` = CASE `id` WHEN ? THEN ? WHEN ? THEN ? END WHERE `id` IN(?, ?)").ExpectExec().
			WithArgs(1, "a", 2, "b", 1, 2).
			WillReturnResult(sqlmock.NewResult(1, 1))
		affected, err := db.UpdateBatch[User](nil).Entities(&User{Id: new(int64(1)), Name: new("a")}, &User{Id: new(int64(2)), Name: new("b"), Email: new("email@example.com")}).
			IncludeDeleted().Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("status").OnUpdate().Value(false, true, func(ctx context.Context) any {
					return 2
				}),
			},
		})
		mock.ExpectPrepare("UPDATE `user` SET `name` = ?, `status` = ? WHERE `id` = ?").ExpectExec().
			WithArgs("a", 2, 1).
			WillReturnResult(sqlmock.NewResult(1, 1))
		affected, err := db.UpdateBatch[User](nil).Entities(&User{Id: new(int64(1)), Name: new("a")}).
			IncludeDeleted().Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
		})
		mock.ExpectPrepare("UPDATE `user` SET `name` = ?, `phone` = NULL, `email` = NULL, `status` = ?, `level` = NULL, `properties` = NULL, `tags` = NULL "+
			"WHERE `id` = ? AND `level` = ?").ExpectExec().
			WithArgs("a", 2, 1, 5).WillReturnResult(sqlmock.NewResult(1, 1))
		affected, err := db.UpdateBatch[User](nil).SqlLogLevel(LogLevel_.Info).Description("test desc").OnDemand(DemandFor[UserSimple]()).
			Entities(&User{Id: new(int64(1)), Name: new("a")}).Required("properties").Assignment(func(a *Assignment) {
			a.SetValue("status", UserStatus(2)).SetValue("tags", nil)
		}).Cond(func(c *Cond) {
			c.Eq("level", 5)
		}).IncludeDeleted().Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
	}
}

func TestDelete(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.Delete[int](nil).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("test must", func() {
			db.Delete[User](nil).Must().Cond(func(c *Cond) {
				c.Error(errors.New("test must"))
			}).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.Delete[User](nil).Cond(func(c *Cond) {
			c.Error(errors.New("cond error"))
		}).Do()
		r.EqualError(err, "cond error")
	}
	{
		db, mock := MockDB(r, nil)
		affected, err := db.Delete[User](nil).Do()
		r.Equal(int64(0), affected)
		r.EqualError(err, "full table modification blocked")

		mock.ExpectPrepare("DELETE FROM `user`").ExpectExec().WithoutArgs().WillReturnResult(sqlmock.NewResult(0, 2))
		affected, err = db.Delete[User](nil).SkipSafety().Do()
		r.Equal(int64(2), affected)
		r.NoError(err)
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, logger, mock := MockDBAndLogger(r, nil)
		mock.ExpectPrepare("DELETE FROM `user` WHERE `id` = ?").ExpectExec().WithArgs(1).WillReturnResult(sqlmock.NewResult(0, 1))
		affected, err := db.Delete[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").Cond(func(c *Cond) {
			c.Eq("Id", 1)
		}).Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
}

func TestDeleteSoftly(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.DeleteSoftly[int](nil).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("test must", func() {
			db.DeleteSoftly[User](nil).Must().Cond(func(c *Cond) {
				c.Error(errors.New("test must"))
			}).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.DeleteSoftly[User](nil).Do()
		r.EqualError(err, "delete softly mode is undefined")
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.DeleteSoftly[User](nil).Cond(func(c *Cond) {
			c.Error(errors.New("cond error"))
		}).Do()
		r.EqualError(err, "cond error")
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.DeleteSoftly[User](nil).Assignment(func(a *Assignment) {
			a.Error(errors.New("assignment error"))
		}).Do()
		r.EqualError(err, "assignment error")
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
		})
		affected, err := db.DeleteSoftly[User](nil).Do()
		r.EqualError(err, "full table modification blocked")
		r.Equal(int64(0), affected)

		mock.ExpectPrepare("UPDATE `user` SET `deleted` = `id` WHERE `deleted` = ?").ExpectExec().WithArgs(0).
			WillReturnResult(sqlmock.NewResult(0, 2))
		affected, err = db.DeleteSoftly[User](nil).SkipSafety().Do()
		r.NoError(err)
		r.Equal(int64(2), affected)
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		log := &MockLogger{}
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
			Logger: log,
		})
		mock.ExpectPrepare("UPDATE `user` SET `deleted` = `id`, `status` = ?, `name` = 'anon' WHERE `id` = ? AND `deleted` = ?").ExpectExec().
			WithArgs(4, 1, 0).WillReturnResult(sqlmock.NewResult(0, 1))
		affected, err := db.DeleteSoftly[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").Assignment(func(a *Assignment) {
			a.SetValue("status", 4).SetExpr("Name", func(e *Expr) {
				e.Text("'anon'")
			})
		}).Cond(func(c *Cond) {
			c.Eq("Id", 1)
		}).Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
		lm := log.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
		})
		mock.ExpectPrepare("UPDATE `user` SET `deleted` = `id` WHERE `id` = ? AND `deleted` = ?").ExpectExec().WithArgs(1, 0).
			WillReturnResult(sqlmock.NewResult(0, 1))
		affected, err := db.DeleteSoftly[User](nil).Cond(func(c *Cond) {
			c.Eq("id", 1)
		}).Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedNullMode(0),
			},
		})
		mock.ExpectPrepare("UPDATE `user` SET `deleted` = NULL WHERE `id` = ? AND `deleted` = ?").ExpectExec().WithArgs(1, 0).
			WillReturnResult(sqlmock.NewResult(0, 1))
		affected, err := db.DeleteSoftly[User](nil).Cond(func(c *Cond) {
			c.Eq("id", 1)
		}).Do()
		r.NoError(err)
		r.Equal(int64(1), affected)
	}

}

func TestCount(t *testing.T) {
	r := require.New(t)
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("not a valid entity type", func() {
			db.Count[int](nil).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		r.PanicsWithError("test must", func() {
			db.Count[User](nil).Must().Cond(func(c *Cond) {
				c.Error(errors.New("test must"))
			}).Do()
		})
	}
	{
		db, _ := MockDB(r, nil)
		_, err := db.Count[User](nil).Cond(func(c *Cond) {
			c.Error(errors.New("cond error"))
		}).Do()
		r.EqualError(err, "cond error")
	}
	{
		ctx := context.WithValue(context.Background(), "test", "test")
		db, logger, mock := MockDBAndLogger(r, nil)
		mock.ExpectPrepare("SELECT COUNT(*) FROM `user` WHERE `level` = ?").ExpectQuery().WithArgs(2).WillReturnRows(mock.NewRows([]string{"count"}).AddRow(10))
		count, err := db.Count[User](ctx).SqlLogLevel(LogLevel_.Info).Description("test desc").Cond(func(c *Cond) {
			c.Eq("Level", 2)
		}).Do()
		r.NoError(err)
		r.Equal(int64(10), count)
		lm := logger.Messages[0]
		r.Equal(ctx, lm.Ctx)
		r.Equal(LogLevel_.Info, lm.Level)
		r.Contains(lm.Msg, "desc: test desc")
	}
	{
		db, mock := MockDB(r, &Config{
			ColumnPolicyConfigs: ColumnPolicyConfigs{
				NewColumnPolicyConfig("deleted").OnDeleteSoftly().AssignedPkMode(0),
			},
		})
		mock.ExpectPrepare("SELECT COUNT(*) FROM `user` WHERE `level` = ? AND `deleted` = ?").ExpectQuery().WithArgs(2, 0).
			WillReturnRows(mock.NewRows([]string{"count"}).AddRow(10))
		_, err := db.Count[User](nil).SqlLogLevel(LogLevel_.Info).Description("test desc").Cond(func(c *Cond) {
			c.Eq("level", 2)
		}).Do()
		r.NoError(err)

		mock.ExpectPrepare("SELECT COUNT(*) FROM `user` WHERE `level` = ?").ExpectQuery().WithArgs(2).
			WillReturnRows(mock.NewRows([]string{"count"}).AddRow(10))
		_, err = db.Count[User](nil).SqlLogLevel(LogLevel_.Info).Description("test desc").Cond(func(c *Cond) {
			c.Eq("level", 2)
		}).IncludeDeleted().Do()
		r.NoError(err)
	}
}

func TestCond(t *testing.T) {
	r := require.New(t)
	{
		a := &argFetcher{}
		c := (&Cond{}).Eq("Eq", a.next("Eq")).Ne("Ne", a.next("Ne")).
			Gt("Gt", a.next("Gt")).Lt("Lt", a.next("Lt")).
			Ge("Ge", a.next("Ge")).Le("Le", a.next("Le")).
			Like("Like", a.next2("Like", func(next string) any { return "%" + next + "%" })).
			LikeLeft("LikeLeft", a.next2("LikeLeft", func(next string) any { return next + "%" })).
			LikeRight("LikeRight", a.next2("LikeRight", func(next string) any { return "%" + next })).
			LikePattern("LikePattern", a.next("LikePattern")).
			In("In", []string{a.next("In"), a.next("In")}).
			Between("Between", a.next("Between"), a.next("Between")).
			IsNull("IsNull").IsNotNull("IsNull").
			Not().Eq("Not", a.next("Not")).
			Or().Eq("OrEq1", a.next("OrEq1")).Eq("OrEq2", a.next("OrEq2"))

		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("Eq = ? AND Ne <> ? AND Gt > ? AND Lt < ? AND Ge >= ? AND Le <= ? AND Like LIKE ? AND LikeLeft LIKE ?"+
			" AND LikeRight LIKE ? AND LikePattern LIKE ? AND In IN(?, ?) AND Between BETWEEN ? AND ? AND IsNull IS NULL"+
			" AND IsNull IS NOT NULL AND NOT Not = ? OR OrEq1 = ? AND OrEq2 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
}

func TestCond_Group(t *testing.T) {
	r := require.New(t)
	{
		a := &argFetcher{}
		c := (&Cond{}).Group(nil).Group(func(c *Cond) {
			c.Eq("c1", a.next("c1")).Or().Eq("c2", a.next("c2"))
		})
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("c1 = ? OR c2 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Group(func(c *Cond) {
			c.Eq("c1", a.next("c1")).Or().Eq("c2", a.next("c2"))
		}).Eq("c3", a.next("c3"))
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("(c1 = ? OR c2 = ?) AND c3 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Group(func(c *Cond) {
			c.Group(func(c *Cond) {
				c.Group(func(c *Cond) {
					c.Eq("c1", a.next("c1")).Or().Eq("c2", a.next("c2"))
				})
			})
		}).Eq("c3", a.next("c3"))
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("(c1 = ? OR c2 = ?) AND c3 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Eq("c1", a.next("c1")).Group(func(c *Cond) {
			c.Eq("c2", a.next("c2")).Or().Eq("c3", a.next("c3"))
		})
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("c1 = ? AND (c2 = ? OR c3 = ?)", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Not().Group(func(c *Cond) {
			c.Eq("c1", a.next("c1")).Eq("c2", a.next("c2"))
		}).Not().Group(func(c *Cond) {
			c.Eq("c3", a.next("c3")).Eq("c4", a.next("c4"))
		})
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("NOT (c1 = ? AND c2 = ?) AND NOT (c3 = ? AND c4 = ?)", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Eq("c1", a.next("c1")).Group(func(c *Cond) {
			c.Error(errors.New("expr error"))
		})
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("c1 = ?", b.b.String())
		r.Equal(a.args, b.args)
		r.EqualError(c.err, "expr error")
	}
}

func TestCond_Expr(t *testing.T) {
	r := require.New(t)
	{
		a := &argFetcher{}
		c := (&Cond{}).Expr(func(c *CondExpr) {
			c.Text("c1 = 'c1'").Text(" AND c2 = ").Arg(a.next("c2"))
		})

		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("c1 = 'c1' AND c2 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Expr(func(c *CondExpr) {
			c.Text("c1 = 'c1'").Text(" AND c2 = ").Arg(a.next("c2"))
		}).Eq("c3", a.next("c3"))

		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("(c1 = 'c1' AND c2 = ?) AND c3 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Group(func(c *Cond) {

		}).Expr(func(c *CondExpr) {
			c.Text("c1 = 'c1'").Text(" AND c2 = ").Arg(a.next("c2"))
		})

		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("c1 = 'c1' AND c2 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Group(func(c *Cond) {
			c.Eq("c1", a.next("c1"))
		}).Expr(func(c *CondExpr) {
			c.Text("c2 = 'c2'").Text(" AND c3 = ").Arg(a.next("c3"))
		})

		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("c1 = ? AND (c2 = 'c2' AND c3 = ?)", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Eq("c1", a.next("c1")).Expr(func(c *CondExpr) {
			c.Error(errors.New("expr error"))
		})
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("c1 = ?", b.b.String())
		r.Equal(a.args, b.args)
		r.EqualError(c.err, "expr error")
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Group(func(s *Cond) {
			s.Expr(func(e *CondExpr) {
				e.Text("c1 = 1 OR c2 = 2")
			})
		}).Eq("c3", a.next("c3"))
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("(c1 = 1 OR c2 = 2) AND c3 = ?", b.b.String())
		r.Equal(a.args, b.args)
	}
	{
		a := &argFetcher{}
		c := (&Cond{}).Not().Expr(func(e *CondExpr) {
			e.Text("c1 = 1 OR c2 = 2")
		})
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.accept(c)
		r.Equal("NOT (c1 = 1 OR c2 = 2)", b.b.String())
		r.Equal(a.args, b.args)
	}
}

type argFetcher struct {
	args []any
	i    int
}

func (a *argFetcher) next(prefix string) string {
	a.i++
	arg := prefix + "_" + strconv.Itoa(a.i)
	a.args = append(a.args, arg)
	return arg
}

func (a *argFetcher) next2(prefix string, actualHandler func(next string) any) string {
	a.i++
	arg := prefix + "_" + strconv.Itoa(a.i)
	if actualHandler != nil {
		a.args = append(a.args, actualHandler(arg))
	} else {
		a.args = append(a.args, arg)
	}
	return arg
}
