package utils

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	ginbinding "github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// BindRequest 统一请求参数绑定。
// 绑定顺序：URI → Query → Body（按 Content-Type 选一种）。
// 额外支持：default tag、ids[]=1&ids[]=2 多值数组、time.Time 字符串解析、文件上传（需用 BindRequestWithFile）。
func BindRequest(c *gin.Context, obj interface{}) error {
	return bindRequest(c, obj, false)
}

// MustBindRequest 绑定失败时自动写 400 响应并返回 false。
func MustBindRequest(c *gin.Context, obj interface{}) bool {
	if err := bindRequest(c, obj, false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error()})
		return false
	}
	return true
}

// BindRequestWithFile 同 BindRequest，额外支持 *multipart.FileHeader 字段。
func BindRequestWithFile(c *gin.Context, obj interface{}) error {
	return bindRequest(c, obj, true)
}

// MustBindRequestWithFile 绑定失败时自动写 400 响应并返回 false。
func MustBindRequestWithFile(c *gin.Context, obj interface{}) bool {
	if err := bindRequest(c, obj, true); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error()})
		return false
	}
	return true
}

func bindRequest(c *gin.Context, obj interface{}, allowFile bool) error {
	if obj == nil {
		return fmt.Errorf("绑定对象不能为 nil")
	}
	rv := reflect.ValueOf(obj)
	if rv.Kind() != reflect.Ptr || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("绑定对象必须是指向结构体的指针")
	}

	// 1. gin 原生 URI 绑定（读路由参数，不消费 body）。
	// 只在结构体确实声明了 uri tag 时才调用，且只有类型转换失败才报错。
	// required 校验留给最后的 validateObj 统一处理，避免因 URI 参数不存在而提前中断。
	if hasUriTag(rv.Elem().Type()) {
		if err := c.ShouldBindUri(obj); err != nil && !isValidationError(err) {
			return fmt.Errorf("URI 参数错误: %w", err)
		}
	}

	// 2. gin 原生 Query 绑定（只读 URL query string，不消费 body）。
	// 使用 ginbinding.Query 而非 ginbinding.Form：
	//   Form  = req.Form  = query + POST body 合并，有 body 时会干扰 step 4
	//   Query = req.URL.Query() = 纯 query string，与 body 互不影响
	// required 等校验错误忽略，交由最后的 validateObj 统一处理。
	if err := c.ShouldBindWith(obj, ginbinding.Query); err != nil && !isValidationError(err) {
		return fmt.Errorf("Query 参数错误: %w", err)
	}

	// 3. 补充：ids[]=1&ids[]=2 多值写法（gin 不支持 [] 后缀，手动处理）
	applyBracketArrayQuery(c, rv.Elem(), rv.Elem().Type())

	// 4. Body 绑定（按 Content-Type 选一种，不与上面冲突）
	if hasBody(c) {
		contentType := c.ContentType()
		switch {
		case strings.Contains(contentType, "multipart/form-data"):
			// gin 原生 multipart 绑定（form tag）
			if err := c.ShouldBindWith(obj, ginbinding.FormMultipart); err != nil {
				return fmt.Errorf("Form 参数错误: %w", err)
			}
			if allowFile {
				if err := bindFileFields(c, rv.Elem(), rv.Elem().Type()); err != nil {
					return err
				}
			}
		case strings.Contains(contentType, "application/x-www-form-urlencoded"):
			// FormPost 只读 POST body，query 已由 step 2 读完，互不干扰
			if err := c.ShouldBindWith(obj, ginbinding.FormPost); err != nil && !isValidationError(err) {
				return fmt.Errorf("Form 参数错误: %w", err)
			}
		default:
			// JSON / XML / 其他，交给 gin 按 Content-Type 自动选
			if err := c.ShouldBindWith(obj, ginbinding.JSON); err != nil && !isEOF(err) {
				return fmt.Errorf("Body 参数错误: %w", err)
			}
		}
	}

	// 5. 补充：default tag（gin 不支持，手动填充未赋值字段）
	applyDefaults(rv.Elem(), rv.Elem().Type())

	// 6. 补充：time.Time 的字符串解析（gin form binding 对 time.Time 支持有限）
	if err := applyTimeFields(c, rv.Elem(), rv.Elem().Type()); err != nil {
		return err
	}

	// 7. go-playground/validator 完整校验（binding tag：required/min/max/email/oneof 等）
	return validateObj(obj)
}

// applyBracketArrayQuery 处理 ids[]=1&ids[]=2 风格的多值 Query 参数。
// gin 原生只支持 ids=1&ids=2（form tag），不识别 [] 后缀，这里补上。
func applyBracketArrayQuery(c *gin.Context, v reflect.Value, t reflect.Type) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)

		if field.Anonymous && fv.Kind() == reflect.Struct {
			applyBracketArrayQuery(c, fv, field.Type)
			continue
		}
		if fv.Kind() == reflect.Struct && !isSpecialType(fv) {
			applyBracketArrayQuery(c, fv, field.Type)
			continue
		}

		if fv.Kind() != reflect.Slice || !fv.CanSet() {
			continue
		}

		tag := field.Tag.Get("form")
		if tag == "" || tag == "-" {
			tag = field.Tag.Get("query")
		}
		if tag == "" || tag == "-" {
			continue
		}

		// 只在 ids[]=... 有值且字段当前为空时填充，避免覆盖 gin 已绑定的 ids=... 值
		if fv.Len() > 0 {
			continue
		}
		values := c.QueryArray(tag + "[]")
		if len(values) == 0 {
			continue
		}
		_ = setSliceValue(fv, values)
	}
}

// applyDefaults 为零值字段填充 default tag 的值。
func applyDefaults(v reflect.Value, t reflect.Type) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)

		if field.Anonymous && fv.Kind() == reflect.Struct {
			applyDefaults(fv, field.Type)
			continue
		}
		if fv.Kind() == reflect.Struct && !isSpecialType(fv) {
			applyDefaults(fv, field.Type)
			continue
		}

		defaultVal := field.Tag.Get("default")
		if defaultVal == "" || !fv.CanSet() {
			continue
		}

		if !isZeroValue(fv) {
			continue
		}

		if fv.Kind() == reflect.Slice {
			_ = setSliceValue(fv, strings.Split(defaultVal, ","))
		} else {
			_ = setFieldValue(fv, defaultVal)
		}
	}
}

// applyTimeFields 对带有 time_format tag 或未被 gin 正确解析的 time.Time 字段做补充解析。
// gin 的 form binding 只支持 unix 时间戳和固定格式，这里统一用多格式尝试。
func applyTimeFields(c *gin.Context, v reflect.Value, t reflect.Type) error {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)

		if field.Anonymous && fv.Kind() == reflect.Struct && !isSpecialType(fv) {
			if err := applyTimeFields(c, fv, field.Type); err != nil {
				return err
			}
			continue
		}
		if fv.Kind() == reflect.Struct && !isSpecialType(fv) {
			if err := applyTimeFields(c, fv, field.Type); err != nil {
				return err
			}
			continue
		}

		if !isSpecialType(fv) || !fv.CanSet() {
			continue
		}

		// 字段已被 gin 赋值（非零值）则跳过
		if !fv.Interface().(time.Time).IsZero() {
			continue
		}

		// 从 form / query / json tag 取参数名
		paramName := field.Tag.Get("form")
		if paramName == "" {
			paramName = field.Tag.Get("query")
		}
		if paramName == "" {
			paramName = field.Tag.Get("json")
		}
		if paramName == "" || paramName == "-" {
			continue
		}

		raw := c.Query(paramName)
		if raw == "" {
			raw = c.PostForm(paramName)
		}
		if raw == "" {
			continue
		}

		t, err := parseTime(raw)
		if err != nil {
			return fmt.Errorf("参数 %s 时间格式错误: %w", paramName, err)
		}
		fv.Set(reflect.ValueOf(t))
	}
	return nil
}

func parseTime(s string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("不支持的格式，请使用 RFC3339 或 2006-01-02 15:04:05")
}

// bindFileFields 处理 *multipart.FileHeader 字段（递归支持嵌入 struct）。
func bindFileFields(c *gin.Context, v reflect.Value, t reflect.Type) error {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)

		if field.Anonymous && fv.Kind() == reflect.Struct {
			if err := bindFileFields(c, fv, field.Type); err != nil {
				return err
			}
			continue
		}

		if field.Type != reflect.TypeOf((*multipart.FileHeader)(nil)) {
			continue
		}
		tag := field.Tag.Get("form")
		if tag == "" || tag == "-" {
			continue
		}
		fileHeader, err := c.FormFile(tag)
		if err != nil {
			if !errors.Is(err, http.ErrMissingFile) && isRequired(field) {
				return fmt.Errorf("文件 %s 不能为空", tag)
			}
			continue
		}
		fv.Set(reflect.ValueOf(fileHeader))
	}
	return nil
}

// validateObj 用 go-playground/validator 执行完整校验。
func validateObj(obj interface{}) error {
	if err := validate.Struct(obj); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) {
			msgs := make([]string, 0, len(errs))
			for _, e := range errs {
				msgs = append(msgs, fmt.Sprintf("参数 %s 校验失败 (%s)", e.Field(), e.Tag()))
			}
			return fmt.Errorf("%s", strings.Join(msgs, "; "))
		}
		return err
	}
	return nil
}

func hasBody(c *gin.Context) bool {
	return c.Request != nil && c.Request.Body != nil && c.Request.ContentLength != 0
}

func isEOF(err error) bool {
	return errors.Is(err, io.EOF) || (err != nil && err.Error() == "EOF")
}

// hasUriTag 递归检查结构体是否有任何字段声明了 uri tag。
func hasUriTag(t reflect.Type) bool {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Tag.Get("uri") != "" {
			return true
		}
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			if hasUriTag(f.Type) {
				return true
			}
		}
	}
	return false
}

// isValidationError 判断 err 是否是 go-playground/validator 的校验错误（如 required 缺失）。
// URI binding 的 required 校验错误应当被忽略，交由最终的 validateObj 统一报告。
func isValidationError(err error) bool {
	var ve validator.ValidationErrors
	return errors.As(err, &ve)
}

// setFieldValue 将字符串赋值给任意基础类型字段（含 time.Time、指针）。
func setFieldValue(field reflect.Value, value string) error {
	if !field.CanSet() {
		return fmt.Errorf("字段不可设置")
	}
	if field.Kind() == reflect.Ptr {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		return setFieldValue(field.Elem(), value)
	}
	if field.Type() == reflect.TypeOf(time.Time{}) {
		t, err := parseTime(value)
		if err != nil {
			return err
		}
		field.Set(reflect.ValueOf(t))
		return nil
	}
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(v)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(v)
	case reflect.Float32, reflect.Float64:
		v, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return err
		}
		field.SetFloat(v)
	case reflect.Bool:
		v, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		field.SetBool(v)
	default:
		return fmt.Errorf("不支持的字段类型: %s", field.Kind())
	}
	return nil
}

// setSliceValue 将字符串列表赋值给 slice 字段。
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

func isRequired(field reflect.StructField) bool {
	return strings.Contains(field.Tag.Get("binding"), "required")
}

func isSpecialType(v reflect.Value) bool {
	return v.Type() == reflect.TypeOf(time.Time{})
}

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
	case reflect.Struct:
		if v.Type() == reflect.TypeOf(time.Time{}) {
			return v.Interface().(time.Time).IsZero()
		}
		return false
	default:
		return false
	}
}

// ==================== 便捷函数 ====================

func BindJSON(c *gin.Context, obj interface{}) error { return c.ShouldBindJSON(obj) }

func MustBindJSON(c *gin.Context, obj interface{}) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求参数错误: " + err.Error()})
		return false
	}
	return true
}

func Param(c *gin.Context, key string) string { return c.Param(key) }

func ParamUint64(c *gin.Context, key string) (uint64, error) {
	v, err := strconv.ParseUint(c.Param(key), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("参数 %s 格式错误", key)
	}
	return v, nil
}

func MustParamUint64(c *gin.Context, key string) (uint64, bool) {
	id, err := ParamUint64(c, key)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return 0, false
	}
	return id, true
}

func Query(c *gin.Context, key string) string { return c.Query(key) }
func DefaultQuery(c *gin.Context, key, defaultValue string) string {
	return c.DefaultQuery(key, defaultValue)
}

func QueryInt(c *gin.Context, key string, defaultValue int) int {
	v, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return defaultValue
	}
	return v
}

func QueryUint64(c *gin.Context, key string, defaultValue uint64) uint64 {
	v, err := strconv.ParseUint(c.Query(key), 10, 64)
	if err != nil {
		return defaultValue
	}
	return v
}

func QueryBool(c *gin.Context, key string, defaultValue bool) bool {
	v, err := strconv.ParseBool(c.Query(key))
	if err != nil {
		return defaultValue
	}
	return v
}

func QueryArray(c *gin.Context, key string) []string {
	if v := c.Query(key); v != "" {
		return strings.Split(v, ",")
	}
	return []string{}
}

func QueryIntArray(c *gin.Context, key string) []int {
	result := make([]int, 0)
	for _, v := range QueryArray(c, key) {
		if i, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			result = append(result, i)
		}
	}
	return result
}
