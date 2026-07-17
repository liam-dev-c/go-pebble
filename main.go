package main

import "solod.dev/so/c"

//so:include <pebble.h>

//so:extern Window
type Window struct {
	_ int
}

//so:extern Layer
type Layer struct {
	_ int
}

//so:extern TextLayer
type TextLayer struct {
	_ int
}

//so:extern GFont
type GFont struct {
	_ int
}

//so:extern GPoint
type GPoint struct {
	x int16
	y int16
}

//so:extern GSize
type GSize struct {
	w int16
	h int16
}

//so:extern GRect
type GRect struct {
	origin GPoint
	size   GSize
}

//so:extern GColor
type GColor struct {
	argb uint8
}

//so:extern GTextAlignment
type GTextAlignment int32

//so:extern WindowHandler
type WindowHandler func(*Window)

//so:extern WindowHandlers
type WindowHandlers struct {
	load      WindowHandler
	appear    WindowHandler
	disappear WindowHandler
	unload    WindowHandler
}

//so:extern
func app_event_loop() {}

//so:extern
func window_create() *Window { return nil }

//so:extern
func window_destroy(w *Window) {}

//so:extern nodecay
func window_set_window_handlers(w *Window, h WindowHandlers) {}

//so:extern
func window_set_background_color(w *Window, color GColor) {}

//so:extern
func window_stack_push(w *Window, animated bool) {}

//so:extern
func window_get_root_layer(w *Window) *Layer { return nil }

//so:extern
func layer_get_bounds(l *Layer) GRect { return GRect{} }

//so:extern
func layer_add_child(parent *Layer, child *Layer) {}

//so:extern
func text_layer_create(frame GRect) *TextLayer { return nil }

//so:extern
func text_layer_destroy(tl *TextLayer) {}

//so:extern
func text_layer_set_text(tl *TextLayer, text string) {}

//so:extern
func text_layer_set_text_alignment(tl *TextLayer, alignment GTextAlignment) {}

//so:extern
func text_layer_set_text_color(tl *TextLayer, color GColor) {}

//so:extern
func text_layer_set_background_color(tl *TextLayer, color GColor) {}

//so:extern
func text_layer_set_font(tl *TextLayer, font GFont) {}

//so:extern
func text_layer_get_layer(tl *TextLayer) *Layer { return nil }

//so:extern
func fonts_get_system_font(key string) GFont { return GFont{} }

var (
	mainWindow *Window
	textLayer  *TextLayer
)

func windowLoad(w *Window) {
	root := window_get_root_layer(w)
	bounds := layer_get_bounds(root)

	textLayer = text_layer_create(GRect{
		origin: GPoint{x: 0, y: bounds.size.h/2 - 14},
		size:   GSize{w: bounds.size.w, h: 28},
	})
	text_layer_set_text(textLayer, "Hello from Go!")
	text_layer_set_text_alignment(textLayer, c.Val[GTextAlignment]("GTextAlignmentCenter"))
	text_layer_set_background_color(textLayer, c.Val[GColor]("GColorClear"))
	text_layer_set_text_color(textLayer, c.Val[GColor]("GColorBlack"))
	text_layer_set_font(textLayer, fonts_get_system_font("RESOURCE_ID_GOTHIC_24_BOLD"))
	layer_add_child(root, text_layer_get_layer(textLayer))
}

func windowUnload(w *Window) {
	text_layer_destroy(textLayer)
	textLayer = nil
}

func main() {
	mainWindow = window_create()
	window_set_background_color(mainWindow, c.Val[GColor]("GColorWhite"))
	window_set_window_handlers(mainWindow, WindowHandlers{
		load:   windowLoad,
		unload: windowUnload,
	})
	window_stack_push(mainWindow, true)

	app_event_loop()

	window_destroy(mainWindow)
}
