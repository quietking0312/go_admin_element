package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// NullString 可空的字符串类型，支持 SQL 扫描和 JSON 序列化
type NullString struct {
	String string
	Valid  bool
}

// Scan 实现 sql.Scanner 接口
func (ns *NullString) Scan(value interface{}) error {
	if value == nil {
		ns.String, ns.Valid = "", false
		return nil
	}
	ns.Valid = true
	switch v := value.(type) {
	case string:
		ns.String = v
	case []byte:
		ns.String = string(v)
	default:
		ns.String = fmt.Sprintf("%v", v)
	}
	return nil
}

// Value 实现 driver.Valuer 接口
func (ns NullString) Value() (driver.Value, error) {
	if !ns.Valid {
		return nil, nil
	}
	return ns.String, nil
}

// MarshalJSON 实现 json.Marshaler 接口
func (ns NullString) MarshalJSON() ([]byte, error) {
	if !ns.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(ns.String)
}

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (ns *NullString) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		ns.String, ns.Valid = "", false
		return nil
	}
	ns.Valid = true
	return json.Unmarshal(data, &ns.String)
}

// NullInt64 可空的 int64 类型
type NullInt64 struct {
	Int64 int64
	Valid bool
}

// Scan 实现 sql.Scanner 接口
func (ni *NullInt64) Scan(value interface{}) error {
	if value == nil {
		ni.Int64, ni.Valid = 0, false
		return nil
	}
	ni.Valid = true
	switch v := value.(type) {
	case int64:
		ni.Int64 = v
	case int32:
		ni.Int64 = int64(v)
	case int:
		ni.Int64 = int64(v)
	case float64:
		ni.Int64 = int64(v)
	case []byte:
		_, err := fmt.Sscanf(string(v), "%d", &ni.Int64)
		return err
	default:
		return fmt.Errorf("cannot scan %T into NullInt64", value)
	}
	return nil
}

// Value 实现 driver.Valuer 接口
func (ni NullInt64) Value() (driver.Value, error) {
	if !ni.Valid {
		return nil, nil
	}
	return ni.Int64, nil
}

// MarshalJSON 实现 json.Marshaler 接口
func (ni NullInt64) MarshalJSON() ([]byte, error) {
	if !ni.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(ni.Int64)
}

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (ni *NullInt64) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		ni.Int64, ni.Valid = 0, false
		return nil
	}
	ni.Valid = true
	return json.Unmarshal(data, &ni.Int64)
}

// NullTime 可空的时间类型
type NullTime struct {
	Time  time.Time
	Valid bool
}

// Scan 实现 sql.Scanner 接口
func (nt *NullTime) Scan(value interface{}) error {
	if value == nil {
		nt.Time, nt.Valid = time.Time{}, false
		return nil
	}
	nt.Valid = true
	switch v := value.(type) {
	case time.Time:
		nt.Time = v
	case []byte:
		return nt.Time.UnmarshalBinary(v)
	case string:
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			t, err = time.Parse("2006-01-02 15:04:05", v)
		}
		nt.Time = t
		return err
	default:
		return fmt.Errorf("cannot scan %T into NullTime", value)
	}
	return nil
}

// Value 实现 driver.Valuer 接口
func (nt NullTime) Value() (driver.Value, error) {
	if !nt.Valid {
		return nil, nil
	}
	return nt.Time, nil
}

// MarshalJSON 实现 json.Marshaler 接口
func (nt NullTime) MarshalJSON() ([]byte, error) {
	if !nt.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(nt.Time)
}

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (nt *NullTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		nt.Time, nt.Valid = time.Time{}, false
		return nil
	}
	nt.Valid = true
	return json.Unmarshal(data, &nt.Time)
}

// Uint64Ptr 返回 uint64 指针
func Uint64Ptr(v uint64) *uint64 {
	return &v
}
