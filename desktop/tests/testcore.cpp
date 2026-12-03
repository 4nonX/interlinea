#include "testcore.h"

#include "iconprovider.h"

#include <QCoreApplication>
#include <QDebug>
#include <QDir>
#include <QElapsedTimer>
#include <QKeyEvent>
#include <QPointer>
#include <QQuickItem>
#include <QQuickWindow>
#include <QRegularExpression>
#include <QSignalSpy>
#include <QTest>
#include <QtQml/qqmlextensionplugin.h>

#include <algorithm>
#include <functional>

Q_IMPORT_QML_PLUGIN(InterlineaPlugin)

QString testCoreProgram()
{
    const QString forced = qEnvironmentVariable("INTERLINEA_CORE");
    if (!forced.isEmpty())
        return forced;
    return CoreLauncher::defaultProgram();
}

TestCore::TestCore()
    : launcher(testCoreProgram(), dir.path() + QStringLiteral("/data"), QStringLiteral("Tess Tester"))
{
}

bool TestCore::start(QString *why)
{
    QSignalSpy started(&launcher, &CoreLauncher::started);
    QSignalSpy failed(&launcher, &CoreLauncher::failed);
    launcher.start();
    for (int i = 0; i < 300 && started.isEmpty() && failed.isEmpty(); ++i)
        QTest::qWait(100);
    if (started.isEmpty()) {
        *why = failed.isEmpty() ? QStringLiteral("no answer") : failed.first().first().toString();
        return false;
    }
    return true;
}

ApiResult waitFor(ApiReply *reply)
{
    QSignalSpy spy(reply, &ApiReply::finished);
    if (!spy.wait(20000))
        return {};
    return spy.first().first().value<ApiResult>();
}

static QString nameOf(QObject *o);

// Text that runs out of its item or out of the part that clips it: the
// rest is not seen, or lies over what is beside it.
static void checkItem(QQuickItem *item, const QRectF &clip, QStringList *found)
{
    if (!item->isVisible() || item->opacity() <= 0.0)
        return;
    QRectF within = clip;
    const QRectF box = item->mapRectToScene(QRectF(0, 0, item->width(), item->height()));
    if (item->inherits("QQuickText") || item->inherits("QQuickTextEdit") || item->inherits("QQuickTextInput")) {
        const QString text = item->property("text").toString();
        const bool wraps = item->property("wrapMode").toInt() != 0;
        const bool elides = item->property("elide").toInt() != 0;
        const qreal content = item->property("contentWidth").toReal();
        const bool plain = !text.trimmed().isEmpty() && !item->inherits("QQuickTextInput") && !text.contains(QLatin1Char('<'));
        if (plain && !wraps && !elides && content > item->width() + 1.5 && item->width() > 0)
            found->append(QStringLiteral("text wider than its place (%1 for %2): \"%3\"").arg(content).arg(item->width()).arg(text.left(80)));
        else if (plain && box.width() > 0 && (box.right() > clip.right() + 1.5 || box.left() < clip.left() - 1.5) && clip.width() > 0)
            found->append(QStringLiteral("text out of its part: \"%1\" (at %2 to %3, the part %4 to %5)")
                              .arg(text.left(80))
                              .arg(box.left())
                              .arg(box.right())
                              .arg(clip.left())
                              .arg(clip.right()));
        else if (QQuickItem *p = item->parentItem(); plain && p && p->inherits("QQuickLayout") && p->width() > 0) {
            const QRectF in = p->mapRectToScene(QRectF(0, 0, p->width(), p->height()));
            if (box.right() > in.right() + 1.5) {
                // A row or column laid out wider than its place is held so by
                // what will not be narrower: the parts at the end of it that
                // run past the place, deepest first.
                QStringList chain;
                std::function<bool(QQuickItem *)> past = [&](QQuickItem *at) {
                    bool deeper = false;
                    for (QQuickItem *c : at->childItems()) {
                        if (!c->isVisible() || c->width() <= 0)
                            continue;
                        const QRectF r = c->mapRectToScene(QRectF(0, 0, c->width(), c->height()));
                        if (r.right() > in.right() + 1.5 && c != item) {
                            deeper = true;
                            if (!past(c) && chain.size() < 4) {
                                const QString said = c->property("text").toString();
                                chain << QStringLiteral("%1%2 (%3 to %4)").arg(nameOf(c), said.isEmpty() ? QString() : QStringLiteral(" \u201c%1\u201d").arg(said.left(30))).arg(r.left()).arg(r.right());
                            }
                        }
                    }
                    return deeper;
                };
                past(p);
                found->append(QStringLiteral("text out of its row or column: \"%1\" (to %2, the column to %3%4)")
                                  .arg(text.left(80)).arg(box.right()).arg(in.right())
                                  .arg(chain.isEmpty() ? QString() : QStringLiteral("; past it: ") + chain.join(QStringLiteral(", "))));
            }
        }
        return;
    }
    // Parts side by side in a row that lie over each other.
    if (item->inherits("QQuickRowLayout") || item->inherits("QQuickRow")) {
        QList<QRectF> boxes;
        for (QQuickItem *c : item->childItems())
            if (c->isVisible() && c->width() > 0 && c->height() > 0 && !c->inherits("QQuickRepeater"))
                boxes << c->mapRectToScene(QRectF(0, 0, c->width(), c->height()));
        for (int a = 0; a < boxes.size(); ++a)
            for (int b = a + 1; b < boxes.size(); ++b)
                if (boxes[a].intersected(boxes[b]).width() > 1.5 && boxes[a].intersected(boxes[b]).height() > 1.5)
                    found->append(QStringLiteral("parts over each other in a row of %1").arg(item->parentItem() ? QString::fromLatin1(item->parentItem()->metaObject()->className()) : QString()));
    }
    // Lists and scrolled parts clip their content; what is scrolled away
    // sideways in a part that scrolls sideways is fine.
    if (item->inherits("QQuickFlickable") && item->property("contentWidth").toReal() > item->width() + 1)
        return;
    if (item->clip())
        within = clip.intersected(box);
    for (QQuickItem *c : item->childItems())
        checkItem(c, within, found);
}

// The part a press at scene point goes to: the topmost visible, enabled
// part there that takes the left button, as the window delivers a press.
// The overlay of popups takes nothing itself; its popups do.
static QQuickItem *topAt(QQuickItem *item, const QPointF &scene)
{
    if (!item->isVisible() || item->opacity() <= 0.0)
        return nullptr;
    const QPointF local = item->mapFromScene(scene);
    if (item->clip() && !item->contains(local))
        return nullptr;
    QList<QQuickItem *> kids = item->childItems();
    std::stable_sort(kids.begin(), kids.end(), [](QQuickItem *a, QQuickItem *b) { return a->z() < b->z(); });
    for (qsizetype i = kids.size() - 1; i >= 0; --i)
        if (QQuickItem *hit = topAt(kids[i], scene))
            return hit;
    if (item->inherits("QQuickOverlay"))
        return nullptr;
    // A text takes a press only on a link of its own, and lets any other
    // through to what is under it.
    if (item->inherits("QQuickText") && !item->property("text").toString().contains(QLatin1String("<a "), Qt::CaseInsensitive))
        return nullptr;
    if (item->isEnabled() && (item->acceptedMouseButtons() & Qt::LeftButton) && item->contains(local))
        return item;
    return nullptr;
}

// The popup an item is in (its popup item's QObject parent), if any.
static QObject *popupOf(QQuickItem *item)
{
    for (QQuickItem *p = item; p; p = p->parentItem())
        if (p->inherits("QQuickPopupItem"))
            return p->parent();
    return nullptr;
}

static QString nameOf(QObject *o)
{
    for (const char *key : {"objectName", "text", "tip", "title", "placeholder"}) {
        const QString v = o->property(key).toString();
        if (!v.isEmpty())
            return v.left(60);
    }
    return QString::fromLatin1(o->metaObject()->className());
}

// Scrolls each Flickable around item so that its middle shows.
static void bringIntoView(QQuickItem *item)
{
    for (QQuickItem *p = item->parentItem(); p; p = p->parentItem()) {
        if (!p->inherits("QQuickFlickable"))
            continue;
        auto *content = p->property("contentItem").value<QQuickItem *>();
        if (!content)
            continue;
        const QPointF mid = item->mapToItem(content, QPointF(item->width() / 2, item->height() / 2));
        const qreal cy = p->property("contentY").toReal(), cx = p->property("contentX").toReal();
        const qreal h = p->height(), w = p->width();
        const qreal oy = p->property("originY").toReal(), ox = p->property("originX").toReal();
        const qreal maxY = std::max(oy, oy + p->property("contentHeight").toReal() - h);
        const qreal maxX = std::max(ox, ox + p->property("contentWidth").toReal() - w);
        if (mid.y() < cy + 8 || mid.y() > cy + h - 8)
            p->setProperty("contentY", std::clamp(mid.y() - h / 2, oy, maxY));
        if (mid.x() < cx + 8 || mid.x() > cx + w - 8)
            p->setProperty("contentX", std::clamp(mid.x() - w / 2, ox, maxX));
    }
}

static QString reachNow(QQuickItem *item, QPointF *at)
{
    QQuickWindow *window = item->window();
    if (!window)
        return QStringLiteral("not in a window");
    for (QQuickItem *p = item; p; p = p->parentItem())
        if (!p->isVisible() || p->opacity() <= 0.0)
            return QStringLiteral("not shown");
    if (!item->isEnabled())
        return QStringLiteral("disabled");
    const QPointF mid = item->mapToScene(QPointF(item->width() / 2, item->height() / 2));
    *at = mid;
    if (!QRectF(0, 0, window->width(), window->height()).contains(mid))
        return QStringLiteral("its middle (%1, %2) is out of the window (%3 by %4)").arg(mid.x()).arg(mid.y()).arg(window->width()).arg(window->height());
    for (QQuickItem *p = item->parentItem(); p; p = p->parentItem())
        if (p->clip() && !p->contains(p->mapFromScene(mid))) {
            const QRectF r = p->mapRectToScene(QRectF(0, 0, p->width(), p->height()));
            return QStringLiteral("its middle (%1, %2) is cut off by %3 (%4, %5 to %6, %7)")
                .arg(mid.x()).arg(mid.y()).arg(nameOf(p)).arg(r.left()).arg(r.top()).arg(r.right()).arg(r.bottom());
        }
    QQuickItem *hit = topAt(window->contentItem(), mid);
    if (hit == item || (hit && item->isAncestorOf(hit)))
        return QString();
    if (!hit)
        return QStringLiteral("it takes no press");
    if (hit->parentItem() && hit->parentItem()->inherits("QQuickOverlay") && !hit->inherits("QQuickPopupItem"))
        return QStringLiteral("a modal dialog's shade is over it");
    QObject *popup = popupOf(hit);
    return QStringLiteral("%1 \"%2\"%3 is over it").arg(QString::fromLatin1(hit->metaObject()->className()), nameOf(popup ? popup : hit),
                                                        popup ? QStringLiteral(" (a popup)") : QString());
}

QString pointerReach(QQuickItem *item, QPointF *at)
{
    // The waits let the app run: the item may be destroyed meanwhile (a
    // row made again when its list changes), and is then not used again.
    QPointer<QQuickItem> held(item);
    bringIntoView(item);
    QString why;
    QElapsedTimer clock;
    clock.start();
    do {
        QTest::qWait(why.isEmpty() && clock.elapsed() == 0 ? 0 : 30);
        if (!held)
            return QStringLiteral("gone");
        // The page may still be laying itself out (a window just resized):
        // scrolled again to where the item is now, as a person would.
        bringIntoView(held);
        why = reachNow(held, at);
    } while (!why.isEmpty() && why != QLatin1String("disabled") && why != QLatin1String("not shown") && clock.elapsed() < 2000);
    return why;
}

// Every button shown must be the part a press at its middle goes to,
// unless a modal dialog stands over it, as it may.
static void checkButtons(QQuickWindow *window, QQuickItem *item, QStringList *found)
{
    if (!item->isVisible() || item->opacity() <= 0.0)
        return;
    if (item->inherits("QQuickAbstractButton") && item->isEnabled() && item->width() > 0 && item->height() > 0) {
        const QPointF mid = item->mapToScene(QPointF(item->width() / 2, item->height() / 2));
        bool shown = QRectF(0, 0, window->width(), window->height()).contains(mid);
        for (QQuickItem *p = item->parentItem(); shown && p; p = p->parentItem())
            shown = !p->clip() || p->contains(p->mapFromScene(mid));
        // Cut off at the side by what holds it, past where scrolling
        // reaches (a row that runs out of its table): part of it cannot be
        // seen or clicked.
        const QRectF box = item->mapRectToScene(QRectF(0, 0, item->width(), item->height())).adjusted(1, 1, -1, -1);
        // Inside something that scrolls, what is outside its view is
        // reached by scrolling: only its content's bounds count, and what
        // holds the scrolling part clips its view, not the button.
        for (QQuickItem *p = item->parentItem(); p; p = p->parentItem()) {
            const bool scrolls = p->inherits("QQuickFlickable");
            if (!p->clip() && !scrolls)
                continue;
            QRectF room = p->mapRectToScene(QRectF(0, 0, p->width(), p->height()));
            if (scrolls)
                if (auto *content = p->property("contentItem").value<QQuickItem *>())
                    room = content->mapRectToScene(QRectF(p->property("originX").toReal(), p->property("originY").toReal(),
                                                          std::max(p->property("contentWidth").toReal(), p->width()),
                                                          std::max(p->property("contentHeight").toReal(), p->height())));
            // At its sides: a row that runs out of its table or panel. (A
            // pane too short for what stands in it, at the least window,
            // is not looked at here.)
            if (box.left() < room.left() || box.right() > room.right()) {
                QString what = nameOf(item);
                if (what.startsWith(QLatin1String("Button_")) || what.startsWith(QLatin1String("IconButton"))) {
                    // What it says, and what holds it up to the nearest
                    // part with a name: enough to find it in the QML.
                    const QString said = item->property("accessibleName").toString().isEmpty() ? item->property("text").toString()
                                                                                               : item->property("accessibleName").toString();
                    if (!said.isEmpty())
                        what += QStringLiteral(" \u201c%1\u201d").arg(said);
                    QStringList chain;
                    for (QQuickItem *a = item->parentItem(); a && chain.size() < 8; a = a->parentItem()) {
                        if (!a->objectName().isEmpty()) {
                            chain << QStringLiteral("\"%1\"").arg(a->objectName());
                            break;
                        }
                        chain << QStringLiteral("%1 (%2 wide)").arg(QString::fromLatin1(a->metaObject()->className()).section(QLatin1Char('_'), 0, 0)).arg(a->width());
                    }
                    what += QStringLiteral(" in ") + chain.join(QStringLiteral(" in "));
                }
                found->append(QStringLiteral("the button \"%1\" (x %2 to %3) runs out of the side of %4 (x %5 to %6), which cuts it off")
                                  .arg(what).arg(box.left()).arg(box.right())
                                  .arg(QString::fromLatin1(p->metaObject()->className())).arg(room.left()).arg(room.right()));
                break;
            }
            if (scrolls)
                break;
        }
        if (shown) {
            QQuickItem *hit = topAt(window->contentItem(), mid);
            // The shade a modal dialog lays over the rest of the window
            // stands there on purpose.
            const bool shade = hit && hit->parentItem() && hit->parentItem()->inherits("QQuickOverlay") && !hit->inherits("QQuickPopupItem");
            if (hit && !shade && hit != item && !item->isAncestorOf(hit)) {
                QObject *over = popupOf(hit);
                const bool modalOver = over && over != popupOf(item) && over->property("modal").toBool();
                if (!modalOver)
                    found->append(QStringLiteral("the button \"%1\" is under %2 \"%3\": a click on it goes there")
                                      .arg(nameOf(item), QString::fromLatin1(hit->metaObject()->className()), nameOf(over ? over : hit)));
            }
        }
    }
    for (QQuickItem *c : item->childItems())
        checkButtons(window, c, found);
}

// Every tip, where it would show, leaves what it tells of free.
static void checkTips(QQuickItem *item, QStringList *found)
{
    if (!item->isVisible() || item->opacity() <= 0.0)
        return;
    for (QObject *o : item->children()) {
        if (!o->inherits("QQuickToolTip") || !o->property("at").isNull())
            continue;
        // Where it will stand when it opens (a closed popup reads 0 for x and y).
        QVariant spot;
        if (o->metaObject()->indexOfMethod("spot()") < 0 || !QMetaObject::invokeMethod(o, "spot", Q_RETURN_ARG(QVariant, spot))) {
            found->append(QStringLiteral("the tip \"%1\" is not the app's ToolTip, which keeps to its place").arg(o->property("text").toString().left(60)));
            continue;
        }
        const QRectF tip = spot.toRectF();
        // As big as its text, or as wide as it may be with its text wrapped.
        auto *text = o->property("contentItem").value<QQuickItem *>();
        const qreal pads = o->property("leftPadding").toReal() + o->property("rightPadding").toReal();
        const qreal most = o->property("maxWidth").isValid() ? o->property("maxWidth").toReal() : 1e9;
        if (!o->property("text").toString().isEmpty() && text
            && (tip.height() < 4 || tip.width() + 0.5 < std::min(most, text->implicitWidth() + pads)))
            found->append(QStringLiteral("the tip \"%1\" is smaller (%2x%3) than its text, which spills over what is under it")
                              .arg(o->property("text").toString().left(60))
                              .arg(tip.width())
                              .arg(tip.height()));
        if (tip.intersects(QRectF(0, 0, item->width(), item->height())))
            found->append(QStringLiteral("the tip \"%1\" stands on what it tells of, %2").arg(o->property("text").toString().left(60), nameOf(item)));
    }
    for (QQuickItem *c : item->childItems())
        checkTips(c, found);
}

QString hoverProblems(QQuickWindow *window)
{
    // Held weakly: hovering one part lets the app run, which may remove
    // another.
    QList<QPointer<QQuickItem>> parts;
    std::function<void(QQuickItem *)> collect = [&](QQuickItem *item) {
        if (!item->isVisible() || item->opacity() <= 0.0)
            return;
        for (QObject *o : item->children())
            if (o->inherits("QQuickToolTip") && item->isEnabled()) {
                parts << item;
                break;
            }
        for (QQuickItem *c : item->childItems())
            collect(c);
    };
    collect(window->contentItem());
    QStringList found;
    for (const QPointer<QQuickItem> &part : parts) {
        QPointF at;
        if (!part || !pointerReach(part, &at).isEmpty())
            continue;
        QTest::mouseMove(window, at.toPoint());
        QObject *tip = nullptr;
        QElapsedTimer clock;
        clock.start();
        while (part && !tip && clock.elapsed() < 1500) {
            QTest::qWait(50);
            if (!part)
                break;
            for (QObject *o : part->children())
                if (o->inherits("QQuickToolTip") && o->property("opened").toBool())
                    tip = o;
        }
        if (!part || !tip)
            continue; // gone, or a tip shown only at times (a part disabled, nothing to say)
        QQuickItem *hit = topAt(window->contentItem(), at);
        if (hit != part && !(hit && part->isAncestorOf(hit)))
            found << QStringLiteral("hovered, \"%1\" is covered by %2: a click there goes to it")
                         .arg(nameOf(part), hit ? QString::fromLatin1(hit->metaObject()->className()) + QLatin1Char(' ') + nameOf(popupOf(hit) ? popupOf(hit) : hit) : QStringLiteral("nothing"));
        QTest::mouseMove(window, QPoint(1, 1));
        QTest::qWait(30);
    }
    return found.join(QLatin1Char('\n'));
}

// The choices (combo boxes) shown, inside dialogs too, depth first.
static void collectChoices(QQuickItem *item, QList<QQuickItem *> *out)
{
    if (!item->isVisible() || item->opacity() <= 0.0)
        return;
    if (item->inherits("QQuickComboBox")) {
        out->append(item);
        return;
    }
    for (QQuickItem *c : item->childItems())
        collectChoices(c, out);
}

static bool waitOpened(QObject *popup, bool opened)
{
    QElapsedTimer clock;
    clock.start();
    while (popup->property("opened").toBool() != opened && clock.elapsed() < 3000)
        QTest::qWait(20);
    return popup->property("opened").toBool() == opened;
}

// Each choice shown is opened: its list must show its rows with their
// text, or say that it has none, never open blank; an editable one must
// take typing.
static void checkChoices(QQuickWindow *window, QStringList *found)
{
    QList<QQuickItem *> boxes;
    collectChoices(window->contentItem(), &boxes);
    for (QQuickItem *box : boxes) {
        if (!box->isEnabled() || box->width() <= 0)
            continue;
        const QString name = !box->objectName().isEmpty() ? box->objectName()
            : !box->property("displayText").toString().isEmpty() ? box->property("displayText").toString()
                                                                 : box->property("placeholder").toString();
        if (box->property("editable").toBool()) {
            auto *input = box->property("contentItem").value<QQuickItem *>();
            if (!input || !input->inherits("QQuickTextInput") || input->property("readOnly").toBool())
                found->append(QStringLiteral("an editable choice takes no typing: \"%1\"").arg(name));
        }
        auto *popup = box->property("popup").value<QObject *>();
        if (!popup || popup->property("opened").toBool())
            continue;
        QMetaObject::invokeMethod(popup, "open");
        if (!waitOpened(popup, true)) {
            found->append(QStringLiteral("a choice does not open: \"%1\"").arg(name));
            continue;
        }
        QTest::qWait(60);
        const int count = box->property("count").toInt();
        auto *list = popup->property("contentItem").value<QQuickItem *>();
        auto *rows = list ? list->property("contentItem").value<QQuickItem *>() : nullptr;
        QStringList shown;
        bool empty = false;
        if (rows) {
            for (QQuickItem *row : rows->childItems()) {
                if (!row->isVisible())
                    continue;
                if (row->inherits("QQuickItemDelegate")) {
                    const QString text = row->property("contentItem").value<QObject *>()->property("text").toString();
                    QString want;
                    QMetaObject::invokeMethod(box, "textAt", Q_RETURN_ARG(QString, want), Q_ARG(int, row->property("index").toInt()));
                    if (text != want)
                        found->append(QStringLiteral("a row of the choice \"%1\" shows \"%2\" for \"%3\"").arg(name, text, want));
                    shown << text;
                } else if (row->objectName() == QLatin1String("emptyChoices") && !row->property("text").toString().isEmpty() && row->height() > 8)
                    empty = true;
            }
        }
        const qreal high = popup->property("height").toReal();
        if (count > 0 && shown.isEmpty())
            found->append(QStringLiteral("the choice \"%1\" opens without its %2 rows (%3 high)").arg(name).arg(count).arg(high));
        else if (count == 0 && !empty)
            found->append(QStringLiteral("the choice \"%1\" opens blank: nothing to choose, and it does not say so (%2 high)").arg(name).arg(high));
        QMetaObject::invokeMethod(popup, "close");
        waitOpened(popup, false);
    }
}

QString layoutProblems(QQuickWindow *window)
{
    // A size asked for may be refused by the system (larger than the
    // screen, at 150 %) and answered later with another: the check waits
    // until the window keeps one size and its content has taken it.
    QSize last = window->size();
    int same = 0;
    for (int i = 0; i < 50 && same < 3; ++i) {
        QTest::qWait(100);
        const QSize now = window->size();
        const QSizeF content = window->contentItem()->size();
        same = (now == last && qFuzzyCompare(content.width(), qreal(now.width())) && qFuzzyCompare(content.height(), qreal(now.height()))) ? same + 1 : 0;
        last = now;
    }
    QTest::qWait(200);
    QStringList found;
    checkItem(window->contentItem(), QRectF(0, 0, window->width(), window->height()), &found);
    checkChoices(window, &found);
    checkButtons(window, window->contentItem(), &found);
    checkTips(window->contentItem(), &found);
    // An open popup has a size: one of none shows what is in it spilt,
    // without its ground.
    std::function<void(QQuickItem *)> popups = [&](QQuickItem *item) {
        if (!item->isVisible())
            return;
        if (item->inherits("QQuickPopupItem") && (item->width() < 1 || item->height() < 1))
            found.append(QStringLiteral("the popup \"%1\" is open at %2x%3").arg(nameOf(item->parent())).arg(item->width()).arg(item->height()));
        for (QQuickItem *c : item->childItems())
            popups(c);
    };
    popups(window->contentItem());
    found.removeDuplicates();
    return found.join(QLatin1Char('\n'));
}

QmlApp::QmlApp(CoreLauncher *core)
    : connections(core)
    , backend(&connections)
{
    Backend::setInstance(&backend);
}

QmlApp::~QmlApp()
{
    Backend::setInstance(nullptr);
}

bool QmlApp::start(QString *why)
{
    // An error of the app's own QML (a name not found, a call on
    // something undefined) fails the test it happens in: such an error
    // stops a button's handler halfway, which a test would not see.
    QTest::failOnWarning(QRegularExpression(QStringLiteral("^qrc:/qt/qml/Interlinea/.*\\b(ReferenceError|TypeError|RangeError|SyntaxError|URIError|EvalError|Error):")));
    engine.addImageProvider(QStringLiteral("icon"), new IconProvider);
    engine.loadFromModule("Interlinea", "Main");
    if (engine.rootObjects().isEmpty()) {
        *why = QStringLiteral("the window did not load");
        return false;
    }
    window = qobject_cast<QQuickWindow *>(engine.rootObjects().first());
    window->resize(1366, 860);
    connections.start();
    for (int i = 0; i < 300 && !(connections.local() && connections.local()->isReady()); ++i)
        QTest::qWait(100);
    if (!connections.local() || !connections.local()->isReady()) {
        *why = QStringLiteral("the core on this computer is not ready");
        return false;
    }
    QTest::qWait(200);
    return true;
}

// Items made by views, and what they hold that is no item (dialogs,
// timers), are only in the item tree.
static QObject *findItem(QQuickItem *in, const QString &name)
{
    for (QQuickItem *c : in->childItems()) {
        if (c->objectName() == name)
            return c;
        for (QObject *o : c->children())
            if (!qobject_cast<QQuickItem *>(o) && o->objectName() == name)
                return o;
        if (QObject *o = findItem(c, name))
            return o;
    }
    return nullptr;
}

QObject *QmlApp::find(const QString &name) const
{
    if (!window)
        return nullptr;
    if (QObject *o = window->findChild<QObject *>(name))
        return o;
    return findItem(window->contentItem(), name);
}

QObject *QmlApp::find(QObject *within, const QString &name) const
{
    if (!within)
        return nullptr;
    if (QObject *o = within->findChild<QObject *>(name))
        return o;
    if (auto *item = qobject_cast<QQuickItem *>(within))
        return findItem(item, name);
    // A dialog or a menu is no item: what it shows hangs below the item
    // that carries its content, with its header and footer beside it.
    if (auto *content = within->property("contentItem").value<QQuickItem *>()) {
        QQuickItem *top = content->parentItem() ? content->parentItem() : content;
        if (top->objectName() == name)
            return top;
        return findItem(top, name);
    }
    return nullptr;
}

QVariant QmlApp::call(QObject *target, const char *method, const QVariantList &a) const
{
    if (!target)
        return {};
    QVariant out;
    QVariantList args = a;
    const auto arg = [&args](int i) { return Q_ARG(QVariant, args[i]); };
    bool ok = false;
    switch (args.size()) {
    case 0:
        ok = QMetaObject::invokeMethod(target, method, Q_RETURN_ARG(QVariant, out));
        break;
    case 1:
        ok = QMetaObject::invokeMethod(target, method, Q_RETURN_ARG(QVariant, out), arg(0));
        break;
    case 2:
        ok = QMetaObject::invokeMethod(target, method, Q_RETURN_ARG(QVariant, out), arg(0), arg(1));
        break;
    case 3:
        ok = QMetaObject::invokeMethod(target, method, Q_RETURN_ARG(QVariant, out), arg(0), arg(1), arg(2));
        break;
    case 4:
        ok = QMetaObject::invokeMethod(target, method, Q_RETURN_ARG(QVariant, out), arg(0), arg(1), arg(2), arg(3));
        break;
    case 5:
        ok = QMetaObject::invokeMethod(target, method, Q_RETURN_ARG(QVariant, out), arg(0), arg(1), arg(2), arg(3), arg(4));
        break;
    default:
        ok = QMetaObject::invokeMethod(target, method, Q_RETURN_ARG(QVariant, out), arg(0), arg(1), arg(2), arg(3), arg(4), arg(5));
        break;
    }
    // A method of C++ that gives nothing back.
    if (!ok) {
        switch (args.size()) {
        case 0:
            ok = QMetaObject::invokeMethod(target, method);
            break;
        case 1:
            ok = QMetaObject::invokeMethod(target, method, arg(0));
            break;
        case 2:
            ok = QMetaObject::invokeMethod(target, method, arg(0), arg(1));
            break;
        default:
            break;
        }
    }
    if (!ok)
        qWarning("QmlApp::call: %s has no %s with %lld arguments", qPrintable(target->objectName()), method, static_cast<long long>(args.size()));
    // A value of JavaScript comes back as a QJSValue: as plain data.
    if (out.metaType() == QMetaType::fromType<QJSValue>())
        out = out.value<QJSValue>().toVariant();
    return out;
}

QVariant QmlApp::call(const QString &name, const char *method, const QVariantList &args) const
{
    return call(find(name), method, args);
}

QVariant QmlApp::get(const QString &name, const char *property) const
{
    QObject *o = find(name);
    QVariant v = o ? o->property(property) : QVariant();
    if (v.metaType() == QMetaType::fromType<QJSValue>())
        v = v.value<QJSValue>().toVariant();
    return v;
}

void QmlApp::show(const QString &page) const
{
    window->setProperty("page", page);
    QTest::qWait(50);
}

void QmlApp::shot(const QString &name) const
{
    const QString dir = qEnvironmentVariable("INTERLINEA_SCREENSHOTS");
    if (dir.isEmpty() || !window)
        return;
    QTest::qWait(150);
    window->grabWindow().save(QStringLiteral("%1/%2.png").arg(dir, name));
}

bool QmlApp::click(QObject *button) const
{
    auto *item = qobject_cast<QQuickItem *>(button);
    if (!item || !button->property("enabled").toBool() || !button->property("visible").toBool())
        return false;
    const QString name = nameOf(button);
    QPointer<QQuickItem> held(item);
    QPointF at;
    const QString why = pointerReach(item, &at);
    if (!why.isEmpty() || !held) {
        qWarning().noquote() << QStringLiteral("cannot click \"%1\": %2").arg(name, why.isEmpty() ? QStringLiteral("gone") : why);
        return false;
    }
    QTest::mouseClick(held->window(), Qt::LeftButton, Qt::NoModifier, at.toPoint());
    QTest::qWait(10);
    return true;
}

bool QmlApp::clickable(const QString &name) const
{
    QObject *b = find(name);
    return b && b->property("enabled").toBool() && b->property("visible").toBool();
}

bool QmlApp::confirm(const QString &name) const
{
    // A ConfirmButton: its button asks, and the question's own button (in
    // its place, or in the popup where its place has no room) answers, both
    // clicked as a person would.
    QObject *c = find(name);
    if (!c || !c->property("asking").isValid())
        return false;
    QObject *ask = nullptr;
    for (QObject *o : c->children())
        if (o->inherits("QQuickAbstractButton") && o->property("visible").toBool())
            ask = o;
    if (!click(ask))
        return false;
    QElapsedTimer clock;
    clock.start();
    while (clock.elapsed() < 2000) {
        QTest::qWait(20);
        if (!c->property("asking").toBool())
            continue;
        QObject *yes = find(c, QStringLiteral("confirmYesHere"));
        if (!yes || !yes->property("visible").toBool())
            yes = find(find(c, QStringLiteral("confirmPopup")), QStringLiteral("confirmYes"));
        if (yes && yes->property("visible").toBool())
            return click(yes);
    }
    qWarning().noquote() << QStringLiteral("\"%1\" did not ask").arg(name);
    return false;
}

bool QmlApp::click(const QString &name) const
{
    // By name, a part made again while the click waited (a row of a list
    // that changed) is looked up again, as a person would find it again.
    QElapsedTimer clock;
    clock.start();
    for (;;) {
        QObject *b = find(name);
        QPointer<QObject> held(b);
        if (click(b))
            return true;
        if (!b || held || clock.elapsed() > 3000)
            return false;
        QTest::qWait(30);
    }
}

bool QmlApp::type(QObject *field, const QString &text, bool clear) const
{
    auto *item = qobject_cast<QQuickItem *>(field);
    if (!item)
        return false;
    item->forceActiveFocus();
    QTest::qWait(20);
    if (clear)
        QMetaObject::invokeMethod(item, "selectAll");
    if (clear && text.isEmpty()) {
        QTest::keyClick(window, Qt::Key_Delete);
        return true;
    }
    // Each character as a key pressed and let go, with its text; after
    // each, what the app does with it happens, and the field must still
    // have the keyboard: one that loses it after a key (a list redrawn
    // that takes the focus) fails the test that types into it.
    const auto holds = [this, item] {
        QQuickItem *f = window->activeFocusItem();
        return f && (f == item || item->isAncestorOf(f));
    };
    for (const QChar ch : text) {
        QKeyEvent press(QEvent::KeyPress, Qt::Key_unknown, Qt::NoModifier, QString(ch));
        QKeyEvent release(QEvent::KeyRelease, Qt::Key_unknown, Qt::NoModifier, QString(ch));
        QCoreApplication::sendEvent(window, &press);
        QCoreApplication::sendEvent(window, &release);
        QTest::qWait(5);
        if (!holds()) {
            qWarning().noquote() << QStringLiteral("typing \"%1\" into \"%2\": the field lost the keyboard after \"%3\"")
                                        .arg(text, nameOf(item), ch);
            return false;
        }
    }
    QTest::qWait(20);
    if (!holds()) {
        qWarning().noquote() << QStringLiteral("typing \"%1\" into \"%2\": the field lost the keyboard after it").arg(text, nameOf(item));
        return false;
    }
    return true;
}

bool QmlApp::type(const QString &name, const QString &text, bool clear) const
{
    return type(find(name), text, clear);
}

QString QmlApp::notice() const
{
    return get(QStringLiteral("toast"), "last").toString();
}

QStringList QmlApp::notices() const
{
    return get(QStringLiteral("toast"), "said").toStringList();
}
