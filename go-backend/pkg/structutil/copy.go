package structutil

import "reflect"

// CopyMatchingFields 使用泛型将源结构体中的字段复制到目标结构体中（仅复制字段名匹配的字段）
// src: 源结构体
// dst: 目标结构体指针
func CopyMatchingFields[S any, D any](src S, dst *D) {
	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst).Elem()

	if srcVal.Kind() == reflect.Ptr {
		srcVal = srcVal.Elem()
	}

	if srcVal.Kind() != reflect.Struct || dstVal.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < dstVal.NumField(); i++ {
		dstField := dstVal.Field(i)
		dstFieldName := dstVal.Type().Field(i).Name

		srcField := srcVal.FieldByName(dstFieldName)
		if !srcField.IsValid() {
			continue
		}

		if srcField.Type().AssignableTo(dstField.Type()) && dstField.CanSet() {
			dstField.Set(srcField)
		}
	}
}
