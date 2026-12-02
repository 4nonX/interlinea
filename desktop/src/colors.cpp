#include "colors.h"

#include "options.h"

#include <QGuiApplication>
#include <QPalette>
#include <QStyleHints>

#ifdef Q_OS_WIN
#include <windows.h>
#endif

namespace {

struct Tokens {
    const char *bg, *rail, *surface, *surface2, *border, *borderStrong, *text, *text2, *text3, *accent, *accentHover, *accentWeak, *accentText,
        *onAccent, *danger;
    // The web app's status and editor colours (styles.css).
    const char *ok, *okBg, *warn, *warnBg, *dangerBg, *server, *serverBg, *rowLine, *activeRow, *termHit, *termLine, *mark, *tagBg,
        *count, *track;
};

const Tokens light{"#f3f5f8", "#e8ecf1", "#ffffff", "#f7f9fb", "#d8dde4", "#b9c1cc", "#1a1f26", "#4c5562", "#66707c",
                   "#1f5bd6", "#1a4db6", "#e8effd", "#1a4aae", "#ffffff", "#aa2219",
                   "#17703f", "#e5f3eb", "#7f5300", "#fff2d4", "#fce8e6", "#4a3aa8", "#eeebfb", "#e9ecf0", "#f4f7fd",
                   "#eef3fd", "#8fb0ef", "#ffe3a3", "#ebe7f7", "#e1e6ed", "#e3e7ed"};
const Tokens darkTokens{"#14171c", "#1a1e24", "#1e232a", "#232931", "#2f3640", "#4a5463", "#e6e9ee", "#b6bec9", "#98a1ad",
                  "#6b9bff", "#86adff", "#1f2c47", "#a9c4ff", "#0c1220", "#ff8a80",
                  "#5fd08f", "#1c3326", "#f0c060", "#3a2f17", "#3d1f1d", "#b7a9ff", "#2a2545", "#2a3038", "#1d2636",
                  "#1f2a40", "#4e6fb0", "#6b5a1f", "#2e2a45", "#2f3640", "#2f3640"};

// More contrast (Theme.qml has the same): black on white or white on black,
// solid borders, colours that keep 7:1 against their ground.
const Tokens contrastLight{"#ffffff", "#ffffff", "#ffffff", "#ffffff", "#000000", "#000000", "#000000", "#000000", "#303030",
                           "#0037a6", "#002a80", "#e6ecfa", "#00247a", "#ffffff", "#8a0000",
                           "#00451c", "#e9f5ee", "#5c3a00", "#fff4d6", "#fde9e7", "#2e1f8a", "#f1eefc", "#595959", "#e6ecfa",
                           "#e6ecfa", "#0037a6", "#ffd54a", "#ece6fa", "#000000", "#000000"};
const Tokens contrastDark{"#000000", "#000000", "#000000", "#0a0a0a", "#ffffff", "#ffffff", "#ffffff", "#ffffff", "#d9d9d9",
                          "#8fb8ff", "#b3d0ff", "#0d1f40", "#cfe0ff", "#000000", "#ff9e9e",
                          "#7dffb0", "#00230f", "#ffd666", "#2b1f00", "#330000", "#d4c9ff", "#1b1340", "#a6a6a6", "#0d1f40",
                          "#0d1f40", "#8fb8ff", "#806000", "#241a40", "#ffffff", "#ffffff"};

} // namespace

namespace Theme {

bool systemContrast()
{
#ifdef Q_OS_WIN
    HIGHCONTRASTW hc{};
    hc.cbSize = sizeof(hc);
    if (SystemParametersInfoW(SPI_GETHIGHCONTRAST, sizeof(hc), &hc, 0))
        return (hc.dwFlags & HCF_HIGHCONTRASTON) != 0;
#endif
    return false;
}

bool contrast()
{
    const QString chosen = Options::contrast();
    if (!chosen.isEmpty())
        return chosen == QLatin1String("on");
    return systemContrast();
}

bool dark()
{
    // The choice made in Settings, then the system's setting.
    const QString chosen = Options::appearance();
    if (!chosen.isEmpty())
        return chosen == QLatin1String("dark");
    const Qt::ColorScheme s = QGuiApplication::styleHints()->colorScheme();
    if (s != Qt::ColorScheme::Unknown)
        return s == Qt::ColorScheme::Dark;
    return QGuiApplication::palette().color(QPalette::Window).lightness() < 128;
}

QColor color(const char *name)
{
    const Tokens &t = contrast() ? (dark() ? contrastDark : contrastLight) : dark() ? darkTokens : light;
    const std::pair<const char *, const char *> all[] = {
        {"bg", t.bg},           {"surface", t.surface},     {"surface2", t.surface2},   {"border", t.border},
        {"borderStrong", t.borderStrong}, {"text", t.text}, {"text2", t.text2},         {"text3", t.text3},
        {"accent", t.accent},   {"accentWeak", t.accentWeak}, {"accentText", t.accentText}, {"danger", t.danger},
        {"dangerBg", t.dangerBg}, {"ok", t.ok},             {"okBg", t.okBg},           {"warn", t.warn},
        {"warnBg", t.warnBg},   {"server", t.server},       {"serverBg", t.serverBg},   {"rowLine", t.rowLine},
        {"activeRow", t.activeRow}, {"termHit", t.termHit}, {"termLine", t.termLine},   {"mark", t.mark},
        {"tagBg", t.tagBg},     {"count", t.count}};
    for (const auto &[k, v] : all) {
        if (qstrcmp(k, name) == 0)
            return QColor(QLatin1String(v));
    }
    return QColor(QLatin1String(t.text));
}

} // namespace Theme
