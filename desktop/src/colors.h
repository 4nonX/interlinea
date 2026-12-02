#pragma once

#include <QColor>

// The colours of the design system the apps share (DESIGN.md), in the
// light or dark variant the system is set to: for what the C++ side draws
// or writes as HTML (tags, marks in segments).
namespace Theme {
bool dark();
// More contrast: chosen in Settings, or else the system's high contrast
// setting (Windows).
bool contrast();
// Whether the system's high contrast setting is on, where it can be read.
bool systemContrast();
// A colour by its web name ("ok", "warnBg", "accent", ...).
QColor color(const char *name);
}
