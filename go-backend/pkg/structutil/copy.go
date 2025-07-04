package structutil

import "reflect"

// CopyMatchingFields 使用泛型将源结构体中的字段复制到目标结构体中（仅复制字段名匹配的字段）
// src: 源结构体
// dst: 目标结构体指针
func CopyMatchingFields[S any, D any](src S, dst *D) {
	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst).Elem()

	// 确保src是结构体
	if srcVal.Kind() == reflect.Ptr {
		srcVal = srcVal.Elem()
	}
	if srcVal.Kind() != reflect.Struct || dstVal.Kind() != reflect.Struct {
		return
	}

	// 遍历目标结构体的字段
	for i := 0; i < dstVal.NumField(); i++ {
		dstField := dstVal.Field(i)
		dstFieldName := dstVal.Type().Field(i).Name

		// 尝试在源结构体中查找同名字段
		srcField := srcVal.FieldByName(dstFieldName)
		if !srcField.IsValid() {
			continue // 源结构体中不存在该字段
		}

		// 检查字段类型是否相同或可转换
		if srcField.Type().AssignableTo(dstField.Type()) && dstField.CanSet() {
			dstField.Set(srcField)
		}
	}
}
