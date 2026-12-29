package tui

import (
	"image/color"
	"reflect"
	"unsafe"
)

func ThemeTokens(light bool) (names []string, colors []color.Color) {
	palette := darkTheme
	if light {
		palette = lightTheme
	}
	value := reflect.ValueOf(&palette).Elem()
	for index := range value.NumField() {
		field := value.Field(index)
		names = append(names, value.Type().Field(index).Name)
		colors = append(colors, *(*color.Color)(unsafe.Pointer(field.UnsafeAddr())))
	}
	return names, colors
}
