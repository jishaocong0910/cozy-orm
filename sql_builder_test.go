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
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSQLBuilder_Text(t *testing.T) {
	r := require.New(t)
	{
		b := newSQLBuilder("", IdentifierDelimiter_.UNDEFINED)
		b.Text("a")
		b.Text(" ").Accept(AcceptSample{})
		b.Text(" ").ForEach(b.Sep(","), []string{"s1", "s2", "s3"}, func(_ int, t string) {
			b.Text(t)
		})
		b.ForEach(b.SepWrap(" (", ",", ")"), []string{"s1", "s2", "s3"}, func(_ int, t string) {
			b.Text(t)
		})
		b.ForEach(b.SepWrap(" (", ",", ")"), nil, func(_ int, t string) {
			b.Text(t)
		})
		b.ForEach(b.SepWrapOpt(" (", ",", ")"), []string{"s1", "s2", "s3"}, func(_ int, t string) {
			b.Text(t)
		})
		b.ForEach(b.SepWrapOpt(" (", ",", ")"), nil, func(_ int, t string) {
			b.Text(t)
		})
		b.Text(" ").Quote("col")
		b.Error(errors.New("test error"))

		r.Equal("a test accept s1,s2,s3 (s1,s2,s3) () (s1,s2,s3) col", b.b.String())
		r.EqualError(b.err, "test error")
	}
	{
		b := newSQLBuilder("", IdentifierDelimiter_.Backtick)
		b.Quote("col")
		r.Equal("`col`", b.b.String())
	}
	{
		b := newSQLBuilder("", IdentifierDelimiter_.DoubleQuote)
		b.Quote("col")
		r.Equal("\"col\"", b.b.String())
	}
	{
		b := newSQLBuilder("", IdentifierDelimiter_.Bracket)
		b.Quote("col")
		r.Equal("[col]", b.b.String())
	}
	{
		b := newSQLBuilder("$", IdentifierDelimiter_.UNDEFINED)
		b.Arg(nil).Arg(nil).Arg(nil)
		r.Equal("$1$2$3", b.b.String())
	}
}

type AcceptSample struct{}

func (a AcceptSample) WriteSQL(b *SQLBuilder) {
	b.Text("test accept")
}
