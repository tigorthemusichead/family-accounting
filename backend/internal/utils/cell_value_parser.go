package utils

import (
	"fmt"
	"strconv"
	"strings"
)

type CellValue struct {
	value interface{}
}

func NewCellValue(val interface{}) CellValue {
	return CellValue{value: val}
}

func (c CellValue) String() string {
	if c.value == nil {
		return ""
	}
	return fmt.Sprintf("%v", c.value)
}

func (c CellValue) Int() (int, error) {
	if c.value == nil {
		return 0, fmt.Errorf("nil value")
	}

	switch v := c.value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		return strconv.Atoi(v)
	default:
		return 0, fmt.Errorf("cannot convert %T to int", c.value)
	}
}

func (c CellValue) IntOrDefault(defaultVal int) int {
	val, err := c.Int()
	if err != nil {
		return defaultVal
	}
	return val
}

func (c CellValue) Float() (float64, error) {
	if c.value == nil {
		return 0, fmt.Errorf("nil value")
	}

	switch v := c.value.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(strings.ReplaceAll(v, ",", ""), 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", c.value)
	}
}

func (c CellValue) FloatOrDefault(defaultVal float64) float64 {
	val, err := c.Float()
	if err != nil {
		return defaultVal
	}
	return val
}
