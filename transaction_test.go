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

package orm_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	orm "github.com/jishaocong0910/cozy-orm"
	"github.com/stretchr/testify/require"
)

func TestTx(t *testing.T) {
	r := require.New(t)
	{
		db, logger, mock := orm.MockDBAndLogger(r, nil)
		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE user setToEntity status=1 WHERE id=?").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		ctx := context.Background()
		r.False(db.InTx(ctx))
		var ctx2 context.Context
		tx := db.Tx(ctx)
		err := tx.TxOptions(nil).Do(func(ctx context.Context) error {
			r.True(db.InTx(ctx))
			ctx2 = ctx
			ts := orm.GetTxStateData(ctx, db)
			r.Equal(ts.Creator, tx)
			r.NotNil(ts.RawTx)
			_, err := db.Mutation(ctx).SqlLogLevel(orm.LogLevel_.Info).BuildSql(func(b *orm.SQLBuilder) {
				b.Text("UPDATE user setToEntity status=1 WHERE id=?").Args(1)
			}).Do()
			return err
		})
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
		l := logger.Messages[0]
		r.Equal("SQL: UPDATE user setToEntity status=1 WHERE id=?; args: 1(int); affected: 1; cost: 0ms", l.Msg)

		ts := orm.GetTxStateData(ctx2, db)
		r.Nil(ts)
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE user setToEntity status=1 WHERE id=?").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectPrepare("UPDATE user setToEntity status=2 WHERE id=?").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			_, err := db.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {
				b.Text("UPDATE user setToEntity status=1 WHERE id=?").Args(1)
			}).Do()
			if err != nil {
				return err
			}

			err = db.Tx(ctx).Do(func(ctx context.Context) error {
				_, err := db.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {
					b.Text("UPDATE user setToEntity status=2 WHERE id=?").Args(1)
				}).Do()
				return err
			})
			if err != nil {
				return err
			}

			return nil
		})
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE user setToEntity status=1 WHERE id=?").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectPrepare("UPDATE user setToEntity status=2 WHERE id=?").ExpectExec().WillReturnError(errors.New("test nested rollback"))
		mock.ExpectRollback()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			_, err := db.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {
				b.Text("UPDATE user setToEntity status=1 WHERE id=?").Args(1)
			}).Do()
			if err != nil {
				return err
			}

			err = db.Tx(ctx).Do(func(ctx context.Context) error {
				_, err := db.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {
					b.Text("UPDATE user setToEntity status=2 WHERE id=?").Args(1)
				}).Do()
				return err
			})
			if err != nil {
				return err
			}

			return nil
		})
		r.EqualError(err, "test nested rollback")
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		db, mock := orm.MockDB(r, nil)
		db2, mock2 := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE user setToEntity status = 1 WHERE id = ?").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectPrepare("UPDATE user setToEntity status = 2 WHERE id = ?").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		mock2.ExpectBegin()
		mock2.ExpectPrepare("UPDATE user setToEntity status = 3 WHERE id = ?").ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
		mock2.ExpectCommit()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			_, err := db.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {
				b.Text("UPDATE user setToEntity status = 1 WHERE id = ?").Args(1)
			}).Do()
			if err != nil {
				return err
			}

			err = db2.Tx(ctx).Do(func(ctx context.Context) error {
				err = db.Tx(ctx).Do(func(ctx context.Context) error {
					_, err = db.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {
						b.Text("UPDATE user setToEntity status = 2 WHERE id = ?").Args(1)
					}).Do()
					return err
				})
				if err != nil {
					return err
				}

				_, err := db2.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {
					b.Text("UPDATE user setToEntity status = 3 WHERE id = ?").Args(1)
				}).Do()
				return err
			})
			if err != nil {
				return err
			}

			return nil
		})
		r.NoError(err)
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		db := orm.Config{}.Build()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			_, err := db.Mutation(ctx).BuildSql(func(b *orm.SQLBuilder) {}).Do()
			return err
		})
		r.EqualError(err, "no available *sql.DB")
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			return errors.New("error")
		})
		r.EqualError(err, "error")
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectRollback()
		tx := db.Tx(nil)
		err := tx.Do(func(ctx context.Context) error {
			return tx.Do(func(ctx context.Context) error {
				return nil
			})
		})
		r.EqualError(err, "transaction instances cannot be reused")
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin().WillReturnError(errors.New("begin error"))
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			return nil
		})
		r.EqualError(err, "begin error")
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			panic(errors.New("panic error"))
		})
		r.ErrorContains(err, "panic error")
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			panic(123)
		})
		r.ErrorContains(err, "123")
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		r.Panics(func() {
			db.Tx(nil).Must().Do(func(ctx context.Context) error {
				panic(errors.New("test panic"))
			})
		})
	}

}

func TestTxHook(t *testing.T) {
	r := require.New(t)
	{
		db, _ := orm.MockDB(r, nil)
		h, ok := db.TxHook(context.Background())
		r.Nil(h)
		r.False(ok)
		h, ok = db.TxHook(context.Background())
		r.Nil(h)
		r.False(ok)
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE `user` SET `email` = ? WHERE `id` = ?").ExpectExec().WithArgs("a1", 1).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectRollback()
		var i int
		var afterCompleteCalled bool
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			_, err := db.Update[orm.User](ctx).Assignment(func(a *orm.Assignment) {
				a.SetValue("email", "a1")
			}).Cond(func(c *orm.Cond) {
				c.Eq("id", 1)
			}).Do()
			if err != nil {
				return err
			}

			if h, ok := db.TxHook(ctx); ok {
				h.BeforeCommit(func(ctx context.Context) error {
					i = 1
					return nil
				})
			}

			h, ok := db.TxHook(ctx)
			r.NotNil(h)
			r.True(ok)

			h.BeforeCommit(func(ctx context.Context) error {
				return errors.New("before hook error")
			})
			h.AfterComplete(func(ctx context.Context, commit bool) {
				afterCompleteCalled = true
				r.False(commit)
			})
			ts := orm.GetTxStateData(ctx, db)

			r.Equal(0, i)
			r.Len(ts.TxHook, 2)
			r.Equal(ts.TxHook[1], h)
			return nil
		})
		fmt.Println(err)
		r.EqualError(err, "before hook error")
		r.Equal(1, i)
		r.True(afterCompleteCalled)
		r.NoError(mock.ExpectationsWereMet())
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE `user` SET `email` = ? WHERE `id` = ?").ExpectExec().WithArgs("a1", 1).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectPrepare("UPDATE `user` SET `email` = ? WHERE `id` = ?").ExpectExec().WithArgs("a2", 2).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()
		ctx := context.WithValue(context.Background(), "key", "value")
		err := db.Tx(ctx).Do(func(ctx context.Context) error {
			_, err := db.Update[orm.User](ctx).Assignment(func(a *orm.Assignment) {
				a.SetValue("email", "a1")
			}).Cond(func(c *orm.Cond) {
				c.Eq("id", 1)
			}).Do()
			if err != nil {
				return err
			}

			if h, ok := db.TxHook(ctx); ok {
				h.BeforeCommit(func(ctx context.Context) error {
					_, err := db.Update[orm.User](ctx).Assignment(func(a *orm.Assignment) {
						a.SetValue("email", "a2")
					}).Cond(func(c *orm.Cond) {
						c.Eq("id", 2)
					}).Do()
					return err
				})
				h.AfterComplete(func(ctx context.Context, commit bool) {
					ts := orm.GetTxStateData(ctx, db)
					val := ctx.Value("key").(string)
					r.True(commit)
					r.Nil(ts)
					r.Equal(val, "value")
				}, "key")
			}
			return nil
		})
		r.NoError(err)
	}
	{
		db, logger, mock := orm.MockDBAndLogger(r, nil)
		mock.ExpectBegin()
		mock.ExpectCommit()
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			if h, ok := db.TxHook(ctx); ok {
				h.AfterComplete(func(ctx context.Context, commit bool) {
					panic("after-complete-hook panic1")
				})
			}
			if h, ok := db.TxHook(ctx); ok {
				h.AfterComplete(func(ctx context.Context, commit bool) {
					panic(errors.New("after-complete-hook panic2"))
				})
			}
			return nil
		})
		r.NoError(err)
		r.Len(logger.Messages, 2)
		r.Equal(orm.LogLevel_.Error, logger.Messages[0].Level)
		r.Contains(logger.Messages[0].Msg, "after-complete-hook panic1")
		r.Equal(orm.LogLevel_.Error, logger.Messages[1].Level)
		r.Contains(logger.Messages[1].Msg, "after-complete-hook panic2")
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectCommit()
		var i int
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			db.Tx(ctx).Must().Do(func(ctx context.Context) error {
				if hook, ok := db.TxHook(ctx); ok {
					hook.BeforeCommit(func(ctx context.Context) error {
						i++
						return nil
					})
				}
				return nil
			})
			return nil
		})
		r.NoError(err)
		r.Equal(1, i)
	}
	{
		db, mock := orm.MockDB(r, nil)
		mock.ExpectBegin()
		mock.ExpectCommit()
		var i int
		err := db.Tx(nil).Do(func(ctx context.Context) error {
			if hook, ok := db.TxHook(ctx); ok {
				hook.BeforeCommit(func(ctx context.Context) error {
					i += 1
					if hook, ok := db.TxHook(ctx); ok {
						hook.BeforeCommit(func(ctx context.Context) error {
							i += 10
							return nil
						})
					}
					return nil
				})
				hook.AfterComplete(func(ctx context.Context, isCommit bool) {
					i += 100
					if db.InTx(ctx) {
						i += 1000
					}
				})
			}
			return nil
		})
		r.NoError(err)
		r.Equal(101, i)
	}
}
