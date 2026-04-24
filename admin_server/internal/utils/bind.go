package utils

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"admin_server/internal/define"

	"github.com/gin-gonic/gin"
)

// BindRequest 统一请求参数绑定函数
// 支持从 JSON、Form、URI、Query 获取参数，以及文件上传
// 优先级: URI > Query > JSON/Form/FormData
//
// 使用示例:
//
//	type CreateUserRequest struct {
// 	    Name   string                `json:"name" form:"name" binding:"required"`
// 	    Avatar *multipart.FileHeader `form:"avatar"`  // 文件上传
// 	}
//
// 	type UpdateUserRequest struct {
// 	    ID     uint64 `uri:"id" binding:"required"`      // 从 URI 获取
// 	    Name   string `json:"name" binding:"required"`  // 从 JSON 获取
// 	    Status int    `query:"status"`                    // 从 Query 获取
// 	}
func BindRequest(c *gin.Context, obj interface{}) error {
	return bindRequest(c, obj, false)
}

// MustBindRequest 绑定请求参数，失败时自动返回错误响应
func MustBindRequest(c *gin.Context, obj interface{}) bool {
	if err := bindRequest(c, obj, false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return false
	}
	// 将参数存入 Session，供后续日志使用
	s := define.MustSessionFromGin(c)
	s.Params = obj
	SetSession(c, s)
	return true
}

// BindRequestWithFile 绑定请求参数（包含文件上传）
func BindRequestWithFile(c *gin.Context, obj interface{}) error {
	return bindRequest(c, obj, true)
}

// MustBindRequestWithFile 绑定请求参数（包含文件上传），失败时自动返回错误响应
func MustBindRequestWithFile(c *gin.Context, obj interface{}) bool {
	if err := bindRequest(c, obj, true); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return false
	}
	// 将参数存入 Session，供后续日志使用
	s := define.MustSessionFromGin(c)
	s.Params = obj
	SetSession(c, s)
	return true
}

// bindRequest 内部实现
func bindRequest(c *gin.Context, obj interface{}, allowFile bool) error {
	if obj == nil {
		return fmt.Errorf("绑定对象不能为 nil")
	}

	// 使用反射获取结构体信息
	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("绑定对象必须是指向结构体的指针")
	}

	v = v.Elem()
	t := v.Type()

	// 第一步：绑定 URI 参数（优先级最高）
	if err := bindUriParams(c, v, t); err != nil {
		return err
	}

	// 第二步：绑定 Query 参数
	if err := bindQueryParams(c, v, t); err != nil {
		return err
	}

	// 第三步：绑定 Body 参数（JSON/Form/文件）
	// 如果请求没有 body，跳过 body 绑定
	if c.Request != nil && c.Request.Body != nil && c.Request.ContentLength != 0 {
		contentType := c.ContentType()
		switch {
		case strings.Contains(contentType, "multipart/form-data"):
			if err := bindMultipartForm(c, v, t, allowFile); err != nil {
				return err
			}
		case strings.Contains(contentType, "application/x-www-form-urlencoded"):
			if err := bindFormData(c, v, t); err != nil {
				return err
			}
		default:
			// 默认尝试 JSON 绑定
			if err := bindJSON(c, v, t); err != nil {
				return err
			}
		}
	}

	// 第四步：执行验证
	if err := validateStruct(v, t); err != nil {
		return err
	}

	return nil
}

// bindUriParams 绑定 URI 参数
func bindUriParams(c *gin.Context, v reflect.Value, t reflect.Type) error {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// 检查是否有 uri 标签
		tag := field.Tag.Get("uri")
		if tag == "" || tag == "-" {
			continue
		}

		// 获取 URI 参数值
		paramValue := c.Param(tag)
		if paramValue == "" {
			// 检查是否有默认值
			if defaultVal := field.Tag.Get("default"); defaultVal != "" {
				paramValue = defaultVal
			} else if isRequired(field) {
				return fmt.Errorf("URI 参数 %s 不能为空", tag)
			} else {
				continue
			}
		}

		// 设置字段值
		if err := setFieldValue(fieldValue, paramValue); err != nil {
			return fmt.Errorf("URI 参数 %s 格式错误: %w", tag, err)
		}
	}

	return nil
}

// bindQueryParams 绑定 Query 参数
func bindQueryParams(c *gin.Context, v reflect.Value, t reflect.Type) error {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// 检查是否有 query 标签
		tag := field.Tag.Get("query")
		if tag == "" || tag == "-" {
			continue
		}

		// 获取 Query 参数值
		queryValue := c.Query(tag)
		if queryValue == "" {
			// 检查是否有默认值
			if defaultVal := field.Tag.Get("default"); defaultVal != "" {
				queryValue = defaultVal
			} else {
				continue
			}
		}

		// 处理数组类型（逗号分隔）
		if fieldValue.Kind() == reflect.Slice {
			values := strings.Split(queryValue, ",")
			if err := setSliceValue(fieldValue, values); err != nil {
				return fmt.Errorf("Query 参数 %s 格式错误: %w", tag, err)
			}
		} else {
			if err := setFieldValue(fieldValue, queryValue); err != nil {
				return fmt.Errorf("Query 参数 %s 格式错误: %w", tag, err)
			}
		}
	}

	return nil
}

// bindJSON 绑定 JSON 参数
func bindJSON(c *gin.Context, v reflect.Value, t reflect.Type) error {
	if c.Request == nil || c.Request.Body == nil {
		return nil
	}

	// 检查 Content-Type 是否为 JSON
	contentType := c.ContentType()
	if contentType != "" && !strings.Contains(contentType, "application/json") {
		return nil
	}

	// 检查是否有 json 标签的字段
	hasJSONField := false
	for i := 0; i < t.NumField(); i++ {
		if tag := t.Field(i).Tag.Get("json"); tag != "" && tag != "-" {
			hasJSONField = true
			break
		}
	}

	if !hasJSONField {
		return nil
	}

	// 使用 gin 的 ShouldBindJSON
	ptr := v.Addr().Interface()
	if err := c.ShouldBindJSON(ptr); err != nil {
		return fmt.Errorf("JSON 参数绑定失败: %w", err)
	}

	return nil
}

// bindFormData 绑定 Form 参数（不含文件）
func bindFormData(c *gin.Context, v reflect.Value, t reflect.Type) error {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// 跳过文件类型
		if field.Type == reflect.TypeOf((*multipart.FileHeader)(nil)) {
			continue
		}

		// 检查是否有 form 标签
		tag := field.Tag.Get("form")
		if tag == "" || tag == "-" {
			continue
		}

		// 获取 Form 参数值
		formValue := c.PostForm(tag)
		if formValue == "" {
			// 检查是否有默认值
			if defaultVal := field.Tag.Get("default"); defaultVal != "" {
				formValue = defaultVal
			} else if isRequired(field) {
				return fmt.Errorf("Form 参数 %s 不能为空", tag)
			} else {
				continue
			}
		}

		// 设置字段值
		if err := setFieldValue(fieldValue, formValue); err != nil {
			return fmt.Errorf("Form 参数 %s 格式错误: %w", tag, err)
		}
	}

	return nil
}

// bindMultipartForm 绑定 multipart/form-data（包含文件）
func bindMultipartForm(c *gin.Context, v reflect.Value, t reflect.Type, allowFile bool) error {
	// 首先绑定普通的 form 字段
	if err := bindFormData(c, v, t); err != nil {
		return err
	}

	// 然后处理文件上传
	if allowFile {
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			fieldValue := v.Field(i)

			// 检查是否是文件类型
			if field.Type != reflect.TypeOf((*multipart.FileHeader)(nil)) {
				continue
			}

			// 获取 form 标签
			tag := field.Tag.Get("form")
			if tag == "" || tag == "-" {
				continue
			}

			// 获取文件
			fileHeader, err := c.FormFile(tag)
			if err != nil {
				if err != http.ErrMissingFile && isRequired(field) {
					return fmt.Errorf("文件 %s 上传失败: %w", tag, err)
				}
				continue
			}

			// 设置文件值
			fieldValue.Set(reflect.ValueOf(fileHeader))
		}
	}

	return nil
}

// setFieldValue 设置字段值
func setFieldValue(field reflect.Value, value string) error {
	if !field.CanSet() {
		return fmt.Errorf("字段不可设置")
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		intVal, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(intVal)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		uintVal, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(uintVal)
	case reflect.Float32, reflect.Float64:
		floatVal, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return err
		}
		field.SetFloat(floatVal)
	case reflect.Bool:
		boolVal, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		field.SetBool(boolVal)
	case reflect.Ptr:
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		return setFieldValue(field.Elem(), value)
	default:
		return fmt.Errorf("不支持的字段类型: %s", field.Kind())
	}

	return nil
}

// setSliceValue 设置切片值
func setSliceValue(field reflect.Value, values []string) error {
	if !field.CanSet() {
		return fmt.Errorf("字段不可设置")
	}

	elemType := field.Type().Elem()
	slice := reflect.MakeSlice(field.Type(), 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		elem := reflect.New(elemType).Elem()
		if err := setFieldValue(elem, value); err != nil {
			return err
		}
		slice = reflect.Append(slice, elem)
	}

	field.Set(slice)
	return nil
}

// isRequired 检查字段是否是必填的
func isRequired(field reflect.StructField) bool {
	binding := field.Tag.Get("binding")
	return strings.Contains(binding, "required")
}

// validateStruct 验证结构体
func validateStruct(v reflect.Value, t reflect.Type) error {
	// 这里可以集成更复杂的验证逻辑
	// 目前只做简单的必填检查
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		if isRequired(field) {
			if isZeroValue(fieldValue) {
				name := field.Name
				if jsonTag := field.Tag.Get("json"); jsonTag != "" {
					name = strings.Split(jsonTag, ",")[0]
				} else if formTag := field.Tag.Get("form"); formTag != "" {
					name = formTag
				} else if queryTag := field.Tag.Get("query"); queryTag != "" {
					name = queryTag
				} else if uriTag := field.Tag.Get("uri"); uriTag != "" {
					name = uriTag
				}
				return fmt.Errorf("参数 %s 不能为空", name)
			}
		}
	}

	return nil
}

// isZeroValue 检查是否为零值
func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Slice:
		return v.Len() == 0
	default:
		return false
	}
}

// ==================== 便捷函数 ====================

// BindJSON 仅绑定 JSON 参数（兼容旧版本）
func BindJSON(c *gin.Context, obj interface{}) error {
	return c.ShouldBindJSON(obj)
}

// MustBindJSON 绑定 JSON 参数，失败时自动返回错误响应（兼容旧版本）
func MustBindJSON(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return false
	}
	return true
}

// Param 获取 URI 参数（兼容旧版本）
func Param(c *gin.Context, key string) string {
	return c.Param(key)
}

// ParamUint64 获取 URI 参数并转换为 uint64（兼容旧版本）
func ParamUint64(c *gin.Context, key string) (uint64, error) {
	value := c.Param(key)
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("参数 %s 格式错误", key)
	}
	return id, nil
}

// MustParamUint64 获取 URI 参数并转换为 uint64，失败时自动返回错误响应（兼容旧版本）
func MustParamUint64(c *gin.Context, key string) (uint64, bool) {
	id, err := ParamUint64(c, key)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return 0, false
	}
	return id, true
}

// Query 获取 Query 参数（兼容旧版本）
func Query(c *gin.Context, key string) string {
	return c.Query(key)
}

// DefaultQuery 获取 Query 参数，如果不存在则返回默认值（兼容旧版本）
func DefaultQuery(c *gin.Context, key string, defaultValue string) string {
	return c.DefaultQuery(key, defaultValue)
}

// QueryInt 获取 Query 参数并转换为 int，如果不存在则返回默认值（兼容旧版本）
func QueryInt(c *gin.Context, key string, defaultValue int) int {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}
	result, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return result
}

// QueryUint64 获取 Query 参数并转换为 uint64，如果不存在则返回默认值（兼容旧版本）
func QueryUint64(c *gin.Context, key string, defaultValue uint64) uint64 {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}
	result, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return defaultValue
	}
	return result
}

// QueryBool 获取 Query 参数并转换为 bool，如果不存在则返回默认值（兼容旧版本）
func QueryBool(c *gin.Context, key string, defaultValue bool) bool {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}
	result, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return result
}

// QueryArray 获取 Query 参数数组（逗号分隔）（兼容旧版本）
func QueryArray(c *gin.Context, key string) []string {
	value := c.Query(key)
	if value == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}

// QueryIntArray 获取 Query 参数数组并转换为 int 切片（兼容旧版本）
func QueryIntArray(c *gin.Context, key string) []int {
	values := QueryArray(c, key)
	result := make([]int, 0, len(values))
	for _, v := range values {
		if i, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			result = append(result, i)
		}
	}
	return result
}

// GetClientIP 获取客户端 IP（兼容旧版本）
func GetClientIP(c *gin.Context) string {
	return c.ClientIP()
}
