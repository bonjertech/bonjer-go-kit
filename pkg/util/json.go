package util

import (
	"reflect"
	"strings"
)

func (pkg *Util) JsonTag(i any, fieldName string) string {
	field, _ := reflect.TypeOf(i).FieldByName(fieldName)

	switch jsonTag := field.Tag.Get("json"); jsonTag {
	case "-":
		return ""
	case "":
		return fieldName
	default:
		parts := strings.Split(jsonTag, ",")
		name := parts[0]
		if name == "" {
			name = fieldName
		}
		return name
	}

}
