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
	"reflect"
)

type mapper interface {
	mapping(columns []string, target any, buffer []any) (dest []any, afterScan func())
}

type entityMapper struct {
	ei *entityInfo
}

func (m entityMapper) mapping(columns []string, target any, buffer []any) (dest []any, afterScan func()) {
	v := reflect.ValueOf(target).Elem()
	dest = buffer[:0]
	var conv []func()
	for _, column := range columns {
		if fi, ok := m.ei.columnToFieldInfoMap[column]; ok {
			field := v.Field(fi.index)
			if c := getFieldConverter(field.Type()); c != nil {
				medium := newBaseValueMappingMedium(c.mediumType)
				dest = append(dest, medium.dest())
				conv = append(conv, func() { c.convert(field, medium.value()) })
				continue
			}
			dest = append(dest, field.Addr().Interface())
			continue
		}
		dest = append(dest, new(any))
	}
	if len(conv) > 0 {
		afterScan = func() {
			for _, f := range conv {
				f()
			}
		}
	}
	return
}

type tupleMapper struct{}

func (m tupleMapper) mapping(columns []string, target any, buffer []any) (dest []any, afterScan func()) {
	v := reflect.ValueOf(target).Elem()
	dest = buffer[:0]
	conv := make([]func(), 0, len(columns))
	for i := range columns {
		if v.NumField() > i {
			field := v.Field(i)
			fieldType := field.Type()
			if c := getFieldConverter(fieldType); c != nil {
				medium := newBaseValueMappingMedium(c.mediumType)
				dest = append(dest, medium.dest())
				conv = append(conv, func() { c.convert(field, medium.value()) })
				continue
			}
			if isStandardValueType(fieldType) {
				medium := newBaseValueMappingMedium(fieldType)
				dest = append(dest, medium.dest())
				conv = append(conv, func() {
					if value := medium.value(); value.IsValid() {
						field.Addr().Elem().Set(value)
					} else {
						field.SetZero()
					}
				})
				continue
			}
			if isValidFieldType(fieldType) || isImplementScannerValuer(fieldType) {
				dest = append(dest, field.Addr().Interface())
				continue
			}
		}
		dest = append(dest, new(any))
	}
	if len(conv) > 0 {
		afterScan = func() {
			for _, f := range conv {
				f()
			}
		}
	}
	return
}

func newMapper(ei *entityInfo, t reflect.Type) (mapper, error) {
	if ei != nil {
		return entityMapper{ei: ei}, nil
	} else if isTupleType(t) {
		return tupleMapper{}, nil
	}
	return nil, errors.New("unsupported mapping type")
}

type baseValueMappingMedium struct {
	ptrToPtr reflect.Value
}

func (m baseValueMappingMedium) dest() any {
	return m.ptrToPtr.Interface()
}

func (m baseValueMappingMedium) value() (result reflect.Value) {
	if ptr := m.ptrToPtr.Elem(); !ptr.IsNil() {
		result = ptr.Elem()
	}
	return result
}

// t 为元组字段的标准值类型或转换器用于扫描的中间类型。
func newBaseValueMappingMedium(t reflect.Type) baseValueMappingMedium {
	return baseValueMappingMedium{ptrToPtr: reflect.New(reflect.PointerTo(t))}
}
