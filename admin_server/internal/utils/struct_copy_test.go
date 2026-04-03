package utils

import (
	"testing"
)

func TestCopyStructByTag_Basic(t *testing.T) {
	type Src struct {
		UserName string  `json:"user_name"`
		Age      int     `json:"age"`
		IsAdmin  bool    `json:"is_admin"`
		Score    float64 `json:"score"`
		Data     []byte  `json:"data"`
	}

	type Dst struct {
		UserName string  `json:"user_name"`
		Age      int     `json:"age"`
		IsAdmin  bool    `json:"is_admin"`
		Score    float64 `json:"score"`
		Data     []byte  `json:"data"`
	}

	src := Src{
		UserName: "Alice",
		Age:      30,
		IsAdmin:  true,
		Score:    99.5,
		Data:     []byte("hello"),
	}
	var dst Dst

	if err := CopyStructByTag(&src, &dst, "json"); err != nil {
		t.Fatalf("copy failed: %v", err)
	}

	if dst.UserName != "Alice" {
		t.Errorf("UserName = %v, want Alice", dst.UserName)
	}
	if dst.Age != 30 {
		t.Errorf("Age = %v, want 30", dst.Age)
	}
	if dst.IsAdmin != true {
		t.Errorf("IsAdmin = %v, want true", dst.IsAdmin)
	}
	if dst.Score != 99.5 {
		t.Errorf("Score = %v, want 99.5", dst.Score)
	}
	if string(dst.Data) != "hello" {
		t.Errorf("Data = %v, want hello", string(dst.Data))
	}
}

func TestCopyStructByTag_TypeConversion(t *testing.T) {
	type Src struct {
		AgeStr string  `json:"age_str"`
		Count  int     `json:"count"`
		Price  float64 `json:"price"`
		Flag   bool    `json:"flag"`
		Raw    []byte  `json:"raw"`
	}

	type Dst struct {
		AgeStr int    `json:"age_str"` // string -> int
		Count  string `json:"count"`   // int -> string
		Price  string `json:"price"`   // float64 -> string
		Flag   string `json:"flag"`    // bool -> string
		Raw    string `json:"raw"`     // []byte -> string
	}

	src := Src{
		AgeStr: "25",
		Count:  100,
		Price:  19.99,
		Flag:   false,
		Raw:    []byte("world"),
	}
	var dst Dst

	if err := CopyStructByTag(&src, &dst, "json"); err != nil {
		t.Fatalf("copy failed: %v", err)
	}

	if dst.AgeStr != 25 {
		t.Errorf("AgeStr = %v, want 25", dst.AgeStr)
	}
	if dst.Count != "100" {
		t.Errorf("Count = %v, want 100", dst.Count)
	}
	if dst.Price != "19.99" {
		t.Errorf("Price = %v, want 19.99", dst.Price)
	}
	if dst.Flag != "false" {
		t.Errorf("Flag = %v, want false", dst.Flag)
	}
	if dst.Raw != "world" {
		t.Errorf("Raw = %v, want world", dst.Raw)
	}
}

func TestCopyStructByTag_BytesAndBoolConversion(t *testing.T) {
	type Src struct {
		NumStr  string `json:"num_str"`
		BoolStr string `json:"bool_str"`
		IntVal  int    `json:"int_val"`
	}

	type Dst struct {
		NumStr  []byte `json:"num_str"`  // string -> []byte
		BoolStr bool   `json:"bool_str"` // string -> bool
		IntVal  bool   `json:"int_val"`  // int -> bool (1=true, 0=false)
	}

	src := Src{
		NumStr:  "12345",
		BoolStr: "true",
		IntVal:  1,
	}
	var dst Dst

	if err := CopyStructByTag(&src, &dst, "json"); err != nil {
		t.Fatalf("copy failed: %v", err)
	}

	if string(dst.NumStr) != "12345" {
		t.Errorf("NumStr = %v, want 12345", string(dst.NumStr))
	}
	if dst.BoolStr != true {
		t.Errorf("BoolStr = %v, want true", dst.BoolStr)
	}
	if dst.IntVal != true {
		t.Errorf("IntVal = %v, want true", dst.IntVal)
	}
}

func TestCopyStructByTag_NestedStruct(t *testing.T) {
	type InnerSrc struct {
		Name string `json:"name"`
	}
	type Src struct {
		Inner InnerSrc `json:"inner"`
	}

	type InnerDst struct {
		Name string `json:"name"`
	}
	type Dst struct {
		Inner InnerDst `json:"inner"`
	}

	src := Src{Inner: InnerSrc{Name: "Nested"}}
	var dst Dst

	if err := CopyStructByTag(&src, &dst, "json"); err != nil {
		t.Fatalf("copy failed: %v", err)
	}

	if dst.Inner.Name != "Nested" {
		t.Errorf("Inner.Name = %v, want Nested", dst.Inner.Name)
	}
}

func TestCopyStructByTag_Pointer(t *testing.T) {
	type Src struct {
		Value string `json:"value"`
	}
	type Dst struct {
		Value *string `json:"value"`
	}

	src := Src{Value: "ptr"}
	var dst Dst

	if err := CopyStructByTag(&src, &dst, "json"); err != nil {
		t.Fatalf("copy failed: %v", err)
	}

	if dst.Value == nil || *dst.Value != "ptr" {
		t.Errorf("Value = %v, want ptr", dst.Value)
	}
}
