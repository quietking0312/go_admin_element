package utils

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// CopyStructByTag 根据指定的 tag 名称，将 src 结构体的值拷贝到 dst 结构体。
// 支持 tag 相同的字段间自动类型转换（string / 数字 / bool / []byte）。
func CopyStructByTag(src, dst interface{}, tagName string) error {
	if src == nil || dst == nil {
		return fmt.Errorf("src or dst is nil")
	}

	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst)

	if dstVal.Kind() != reflect.Ptr || dstVal.IsNil() {
		return fmt.Errorf("dst must be a non-nil pointer")
	}

	// 解引用指针，获取实际值
	srcElem := indirect(srcVal)
	dstElem := indirect(dstVal)

	if srcElem.Kind() != reflect.Struct || dstElem.Kind() != reflect.Struct {
		return fmt.Errorf("src and dst must be struct or pointer to struct")
	}

	return copyStructByTagValue(srcElem, dstElem, tagName)
}

// copyStructByTagValue 执行实际的字段匹配与拷贝
func copyStructByTagValue(srcVal, dstVal reflect.Value, tagName string) error {
	dstType := dstVal.Type()

	// 先建立 src 的 tag -> fieldValue 映射
	srcFields := buildTagMap(srcVal, tagName)

	for i := 0; i < dstType.NumField(); i++ {
		dstField := dstType.Field(i)
		dstFieldVal := dstVal.Field(i)

		// 跳过不可导出的字段
		if !dstFieldVal.CanSet() {
			continue
		}

		// 处理嵌套结构体（匿名嵌入或普通结构体字段）
		if dstFieldVal.Kind() == reflect.Struct && dstField.Type != reflect.TypeOf([]byte{}) {
			if srcFieldVal, ok := srcFields[getTagValue(dstField, tagName)]; ok && srcFieldVal.Kind() == reflect.Struct {
				if err := copyStructByTagValue(indirect(srcFieldVal), dstFieldVal, tagName); err != nil {
					return err
				}
			}
			continue
		}

		dstTag := getTagValue(dstField, tagName)
		if dstTag == "" || dstTag == "-" {
			continue
		}

		srcFieldVal, ok := srcFields[dstTag]
		if !ok {
			continue
		}

		converted, err := convertValue(srcFieldVal, dstField.Type)
		if err != nil {
			continue // 转换失败则跳过该字段，保持零值
		}
		dstFieldVal.Set(converted)
	}

	return nil
}

// buildTagMap 构建 tag -> reflect.Value 的映射
func buildTagMap(v reflect.Value, tagName string) map[string]reflect.Value {
	m := make(map[string]reflect.Value)
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldVal := v.Field(i)

		if !fieldVal.CanInterface() {
			continue
		}

		tag := getTagValue(field, tagName)
		if tag == "" || tag == "-" {
			continue
		}

		m[tag] = fieldVal
	}
	return m
}

// getTagValue 获取结构体字段指定 tag 的名称部分（逗号前的内容）
func getTagValue(field reflect.StructField, tagName string) string {
	tag := field.Tag.Get(tagName)
	if idx := strings.Index(tag, ","); idx != -1 {
		tag = tag[:idx]
	}
	return tag
}

// indirect 解引用指针和接口，直到获取非指针值
func indirect(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return v
		}
		v = v.Elem()
	}
	return v
}

// convertValue 将 src 值转换为目标类型，支持 string / 数字 / bool / []byte 互转
func convertValue(src reflect.Value, dstType reflect.Type) (reflect.Value, error) {
	src = indirect(src)
	if !src.IsValid() {
		return reflect.Value{}, fmt.Errorf("invalid source value")
	}

	srcType := src.Type()

	// 同类型直接返回
	if srcType.ConvertibleTo(dstType) && srcType.AssignableTo(dstType) {
		return src, nil
	}

	// 处理指针目标类型
	if dstType.Kind() == reflect.Ptr {
		elemType := dstType.Elem()
		converted, err := convertValue(src, elemType)
		if err != nil {
			return reflect.Value{}, err
		}
		ptr := reflect.New(elemType)
		ptr.Elem().Set(converted)
		return ptr, nil
	}

	// 统一提取基础值
	var strVal string
	switch src.Kind() {
	case reflect.String:
		strVal = src.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		strVal = strconv.FormatInt(src.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		strVal = strconv.FormatUint(src.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		strVal = strconv.FormatFloat(src.Float(), 'f', -1, 64)
	case reflect.Bool:
		strVal = strconv.FormatBool(src.Bool())
	default:
		// 处理 []byte
		if srcType == reflect.TypeOf([]byte{}) {
			strVal = string(src.Bytes())
		} else {
			return reflect.Value{}, fmt.Errorf("unsupported source type: %v", srcType)
		}
	}

	// 根据目标类型转换
	switch dstType.Kind() {
	case reflect.String:
		return reflect.ValueOf(strVal).Convert(dstType), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(strVal, 10, 64)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(n).Convert(dstType), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(strVal, 10, 64)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(n).Convert(dstType), nil
	case reflect.Float32, reflect.Float64:
		n, err := strconv.ParseFloat(strVal, 64)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(n).Convert(dstType), nil
	case reflect.Bool:
		b, err := strconv.ParseBool(strVal)
		if err != nil {
			return reflect.Value{}, err
		}
		return reflect.ValueOf(b).Convert(dstType), nil
	default:
		if dstType == reflect.TypeOf([]byte{}) {
			return reflect.ValueOf([]byte(strVal)), nil
		}
		return reflect.Value{}, fmt.Errorf("unsupported dst type: %v", dstType)
	}
}
