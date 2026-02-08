package main

// Provide weak stub implementations for functions that exist in modern
// GLib/GTK2 headers but are missing from Kindle's older shared libraries.
// go-gtk references these but our app doesn't call them.

// #cgo pkg-config: gtk+-2.0
// #cgo CFLAGS: -Wno-incompatible-pointer-types -Wno-deprecated-declarations
//
// #include <gtk/gtk.h>
// #include <gio/gio.h>
//
// // --- GLib stubs (Kindle has glib ~2.29, missing 2.32+ APIs) ---
//
// __attribute__((weak))
// GBytes* g_bytes_new_take(gpointer data, gsize size) {
//     (void)data; (void)size;
//     return NULL;
// }
//
// __attribute__((weak))
// void g_bytes_unref(GBytes *bytes) {
//     (void)bytes;
// }
//
// // --- GIO stubs ---
//
// __attribute__((weak))
// GIcon* g_file_info_get_symbolic_icon(GFileInfo *info) {
//     (void)info;
//     return NULL;
// }
//
// __attribute__((weak))
// GInputStream* g_memory_input_stream_new_from_bytes(GBytes *bytes) {
//     (void)bytes;
//     return NULL;
// }
//
// // --- GTK stubs (missing from Kindle's customized GTK build) ---
//
// __attribute__((weak))
// GdkWindow* gtk_button_get_event_window(GtkButton *button) {
//     return gtk_widget_get_window(GTK_WIDGET(button));
// }
//
// __attribute__((weak))
// GtkWidget* gtk_font_selection_dialog_get_font_selection(GtkFontSelectionDialog *fsd) {
//     (void)fsd;
//     return NULL;
// }
import "C"
