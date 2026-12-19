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
	"database/sql/driver"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	_ "unsafe"

	"github.com/stretchr/testify/require"
)

func TestIsValidFieldType(t *testing.T) {
	r := require.New(t)
	r.True(isValidFieldType(reflect.TypeFor[*int]()))
	r.True(isValidFieldType(reflect.TypeFor[*time.Time]()))
	r.False(isValidFieldType(reflect.TypeFor[int]()))
	r.True(isValidFieldType(reflect.TypeFor[[]byte]()))
	r.False(isValidFieldType(reflect.TypeFor[[]int]()))
	r.False(isValidFieldType(reflect.TypeFor[*[]int]()))
	r.False(isValidFieldType(reflect.TypeFor[*complex64]()))
	r.True(isValidFieldType(reflect.TypeFor[*ConvInt]()))
	r.False(isValidFieldType(reflect.TypeFor[ConvInt]()))
	r.True(isValidFieldType(reflect.TypeFor[*ConvStruct]()))
	r.False(isValidFieldType(reflect.TypeFor[ConvStruct]()))
	r.True(isValidFieldType(reflect.TypeFor[ConvSlice]()))
	r.True(isValidFieldType(reflect.TypeFor[*ConvSlice]()))
	r.True(isValidFieldType(reflect.TypeFor[ConvMap]()))
	r.True(isValidFieldType(reflect.TypeFor[*ConvMap]()))
	r.False(isValidFieldType(reflect.TypeFor[ConvBytes]()))
	r.True(isValidFieldType(reflect.TypeFor[*ConvBytes]()))
	r.False(isValidFieldType(reflect.TypeFor[ConvTime]()))
	r.True(isValidFieldType(reflect.TypeFor[*ConvTime]()))
	r.False(isValidFieldType(reflect.TypeFor[ScannerValuerInt]()))
	r.True(isValidFieldType(reflect.TypeFor[*ScannerValuerInt]()))
	r.False(isValidFieldType(reflect.TypeFor[ScannerValuerStruct]()))
	r.True(isValidFieldType(reflect.TypeFor[*ScannerValuerStruct]()))
	r.True(isValidFieldType(reflect.TypeFor[ScannerValuerSlice]()))
	r.True(isValidFieldType(reflect.TypeFor[*ScannerValuerSlice]()))
	r.True(isValidFieldType(reflect.TypeFor[ScannerValuerMap]()))
	r.True(isValidFieldType(reflect.TypeFor[*ScannerValuerMap]()))
}

func TestIsImplementConvert(t *testing.T) {
	r := require.New(t)
	r.True(isImplementConverter(reflect.TypeFor[*ImplementConvertSample]()))
	r.True(isImplementConverter(reflect.TypeFor[*ImplementConvertSample2]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample3]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample4]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample5]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample6]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample7]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample8]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample9]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample10]()))
	r.False(isImplementConverter(reflect.TypeFor[*ImplementConvertSample11]()))
}

func TestIsTupleType(t *testing.T) {
	r := require.New(t)
	r.False(isTupleType(reflect.TypeFor[ConvStruct]()))
	r.True(isTupleType(reflect.TypeFor[Tuple[string]]()))
	r.True(isTupleType(reflect.TypeFor[Tuple2[string, string]]()))
	r.True(isTupleType(reflect.TypeFor[Tuple3[string, string, string]]()))
	r.True(isTupleType(reflect.TypeFor[Tuple4[string, string, string, string]]()))
	r.True(isTupleType(reflect.TypeFor[Tuple5[string, string, string, string, string]]()))
	r.True(isTupleType(reflect.TypeFor[Tuple6[string, string, string, string, string, string]]()))
}

func TestIsEntityType(t *testing.T) {
	r := require.New(t)
	r.True(isEntityType(reflect.TypeFor[ConvStruct]()))
	r.False(isEntityType(reflect.TypeFor[Tuple[string]]()))
	r.False(isEntityType(reflect.TypeFor[Tuple2[string, string]]()))
	r.False(isEntityType(reflect.TypeFor[Tuple3[string, string, string]]()))
	r.False(isEntityType(reflect.TypeFor[Tuple4[string, string, string, string]]()))
	r.False(isEntityType(reflect.TypeFor[Tuple5[string, string, string, string, string]]()))
	r.False(isEntityType(reflect.TypeFor[Tuple6[string, string, string, string, string, string]]()))
}

type ConvInt int

func (c ConvInt) ToArg() string {
	return ""
}

func (c *ConvInt) ToField(src string) {
	i, _ := strconv.ParseInt(src, 10, 64)
	*c = ConvInt(i)
}

type ConvStruct struct {
	Field1 string `json:"field1"`
	Field2 string `json:"field2"`
}

func (c ConvStruct) ToArg() string {
	return ""
}

func (c *ConvStruct) ToField(src string) {
	json.Unmarshal([]byte(src), c)
}

type ConvSlice []string

func (m ConvSlice) ToArg() string {
	return ""
}

func (m *ConvSlice) ToField(src string) {
	*m = strings.Split(src, ",")
}

type ConvMap map[string]string

func (c ConvMap) ToArg() string {
	return ""
}

func (c *ConvMap) ToField(src string) {
	json.Unmarshal([]byte(src), c)
}

type ConvBytes struct {
	str string
}

func (c ConvBytes) ToArg() []byte {
	return []byte(c.str)
}

func (c *ConvBytes) ToField(src []byte) {
	c.str = string(src)
}

type ConvTime struct {
	str string
}

func (c ConvTime) ToArg() *time.Time {
	if t, err := time.Parse(time.DateTime, c.str); err != nil {
		return &t
	}
	return nil
}

func (c *ConvTime) ToField(src *time.Time) {
	c.str = src.Format(time.DateTime)
}

type ScannerValuerInt struct {
}

func (s ScannerValuerInt) Value() (driver.Value, error) {
	return nil, nil
}

func (s ScannerValuerInt) Scan(src any) error {
	return nil
}

type ScannerValuerStruct int

func (s ScannerValuerStruct) Value() (driver.Value, error) {
	return nil, nil
}

func (s ScannerValuerStruct) Scan(src any) error {
	return nil
}

type ScannerValuerSlice []string

func (s ScannerValuerSlice) Value() (driver.Value, error) {
	return nil, nil
}

func (s ScannerValuerSlice) Scan(src any) error {
	return nil
}

type ScannerValuerMap map[string]string

func (s ScannerValuerMap) Value() (driver.Value, error) {
	return nil, nil
}

func (s ScannerValuerMap) Scan(src any) error {
	return nil
}

type ImplementConvertSample struct {
}

func (d ImplementConvertSample) ToArg() string {
	return ""
}

func (d *ImplementConvertSample) ToField(string) {
}

type ImplementConvertSample2 struct {
}

func (d *ImplementConvertSample2) ToArg() string {
	return ""
}

func (d *ImplementConvertSample2) ToField(string) {
}

type ImplementConvertSample3 struct {
}

func (d *ImplementConvertSample3) ToArg(string) string {
	return ""
}

func (d *ImplementConvertSample3) ToField(string) {
}

type ImplementConvertSample4 struct {
}

func (d *ImplementConvertSample4) ToArg() (string, string) {
	return "", ""
}

func (d *ImplementConvertSample4) ToField(string) {
}

type ImplementConvertSample5 struct {
}

func (d *ImplementConvertSample5) ToArg() ConvInt {
	return 0
}

func (d *ImplementConvertSample5) ToField(string) {
}

type ImplementConvertSample6 struct {
}

func (d ImplementConvertSample6) ToArg() string {
	return ""
}

func (d *ImplementConvertSample6) ToField(src, src2 string) {
}

type ImplementConvertSample7 struct {
}

func (d ImplementConvertSample7) ToArg() int {
	return 0
}

func (d *ImplementConvertSample7) ToField(ConvInt) {
}

type ImplementConvertSample8 struct {
}

func (d ImplementConvertSample8) ToArg() string {
	return ""
}

func (d *ImplementConvertSample8) ToField(string) string {
	return ""
}

type ImplementConvertSample9 struct {
}

func (d ImplementConvertSample9) ToArg() string {
	return ""
}

func (d ImplementConvertSample9) ToField(string) {
}

type ImplementConvertSample10 struct {
}

func (d ImplementConvertSample10) ToArg() string {
	return ""
}

type ImplementConvertSample11 struct {
}

func (d *ImplementConvertSample11) ToArg() complex64 {
	return 1 + 2i
}

func (d *ImplementConvertSample11) ToField(complex64) {
}
