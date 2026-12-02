#include "testcore.h"
#include "colors.h"
#include "updatecheck.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QQuickItem>
#include <QQuickWindow>
#include <QSettings>
#include <QStandardPaths>
#include <QStyleHints>
#include <QGuiApplication>
#include <QTest>
#include <QFile>
#include <QUrl>

// The window as a whole: its pages at the sizes windows have, the
// settings worked with as a person does, and a core that fails to start.
class TestUi : public QObject {
    Q_OBJECT
private slots:
    void initTestCase()
    {
        qRegisterMetaType<ApiResult>("ApiResult");
        QStandardPaths::setTestModeEnabled(true);
        QCoreApplication::setOrganizationName(QStringLiteral("InterlineaTests"));
        QCoreApplication::setApplicationName(QStringLiteral("tst_ui"));
        QSettings().clear();
        qputenv("INTERLINEA_SECRETS_FILE", m_tmp.filePath(QStringLiteral("sign-ins.json")).toUtf8());
    }

    void everyPageAtEverySize()
    {
        TestCore core;
        QmlApp app(&core.launcher);
        QString why;
        QVERIFY2(app.start(&why), qPrintable(why));
        // Something on each page: a memory, a termbase, a project.
        QVERIFY(waitFor(app.api()->post(QStringLiteral("/api/memories"), QJsonObject{{"name", "Weber DE-EN"}, {"sourceLang", "de-DE"}, {"targetLang", "en-GB"}})).ok());
        QVERIFY(waitFor(app.api()->post(QStringLiteral("/api/termbases"), QJsonObject{{"definition", QJsonObject{{"name", "Kanzlei Weber"}, {"languages", QJsonArray{"de-DE", "en-GB"}}}}})).ok());
        QJsonObject settings = waitFor(app.api()->get(QStringLiteral("/api/projects/defaults"))).object();
        settings.insert("name", QStringLiteral("Mietvertrag Hofmann mit einem langen Namen, der nicht auf eine Zeile passt"));
        settings.insert("sourceLang", "de-DE");
        settings.insert("targetLangs", QJsonArray{"en-GB", "fr-FR"});
        QVERIFY(waitFor(app.api()->post(QStringLiteral("/api/projects"), QJsonObject{{"settings", settings}, {"files", QJsonArray{QJsonObject{{"name", "a.txt"}, {"role", "translatable"}, {"data", QString::fromLatin1(QByteArray("Der Mieter zahlt.").toBase64())}}}}})).ok());
        app.call(QStringLiteral("projectsPage"), "reload");
        for (const QString page : {"projects", "memories", "terminology", "settings", "new"}) {
            if (page == QLatin1String("new"))
                app.call(app.window, "newProject", {QVariantList{}});
            else
                app.show(page);
            for (const QSize size : {QSize(800, 520), QSize(900, 600), QSize(1280, 800), QSize(1920, 1080)}) {
                app.window->resize(size);
                const QString broken = layoutProblems(app.window);
                QVERIFY2(broken.isEmpty(), qPrintable(QStringLiteral("%1 at %2x%3 (the window %4x%5):\n%6").arg(page).arg(size.width()).arg(size.height()).arg(app.window->width()).arg(app.window->height()).arg(broken)));
            }
            // Each part with a tip, hovered till the tip shows, is still
            // the part a click there goes to.
            const QString covered = hoverProblems(app.window);
            QVERIFY2(covered.isEmpty(), qPrintable(QStringLiteral("%1:\n%2").arg(page, covered)));
            app.shot(page);
        }
    }

    void settings()
    {
        TestCore core;
        QmlApp app(&core.launcher);
        QString why;
        QVERIFY2(app.start(&why), qPrintable(why));
        app.show(QStringLiteral("settings"));
        const QString here = app.connections.local()->id();

        // Help, About Interlinea opens a window with the version, from
        // which the licence is read.
        QVERIFY(app.find(QStringLiteral("aboutItem")));
        app.call(QStringLiteral("aboutItem"), "triggered");
        QTRY_VERIFY(app.get(QStringLiteral("about"), "opened").toBool());
        QCOMPARE(app.get(QStringLiteral("aboutVersion"), "text").toString(), QStringLiteral("Interlinea ") + app.backend.version());
        QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
        QVERIFY(app.click(QStringLiteral("aboutLicence")));
        QTRY_VERIFY(app.get(QStringLiteral("aboutLicenceText"), "opened").toBool());
        app.call(QStringLiteral("aboutLicenceText"), "close");
        app.call(QStringLiteral("about"), "close");
        QTRY_VERIFY(!app.get(QStringLiteral("about"), "opened").toBool());

        // The licence, in full.
        QVERIFY(app.click(QStringLiteral("readLicence")));
        QTRY_VERIFY(app.get(QStringLiteral("licence"), "opened").toBool());
        const QString said = app.backend.licence();
        QVERIFY(said.startsWith(QStringLiteral("Interlinea\nCopyright (C) 2026 Dan Dreßen")));
        QVERIFY(said.contains(QStringLiteral("GNU AFFERO GENERAL PUBLIC LICENSE")) && said.contains(QStringLiteral("END OF TERMS AND CONDITIONS")));
        QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
        app.call(QStringLiteral("licence"), "close");

        // Your name, typed: kept by the core.
        QVERIFY(app.type(QStringLiteral("userName"), QStringLiteral("Tess Translator")));
        QTest::keyClick(app.window, Qt::Key_Tab);
        QTRY_COMPARE_WITH_TIMEOUT(app.notice(), QStringLiteral("Your name is Tess Translator"), 10000);
        const QString me = app.connections.local()->user().value("id").toVariant().toString();
        QCOMPARE(waitFor(app.api()->get(QStringLiteral("/api/users/") + me)).object().value("name").toString(), QStringLiteral("Tess Translator"));

        // A translation service: the form follows the service chosen; its key
        // goes to the core and never comes back.
        QTRY_VERIFY_WITH_TIMEOUT(app.clickable(QStringLiteral("addProvider:") + here), 10000);
        QVERIFY(app.click(QStringLiteral("addProvider:") + here));
        QObject *form = app.find(QStringLiteral("providerForm"));
        QVERIFY(form);
        QTRY_VERIFY_WITH_TIMEOUT(form->property("kinds").toList().size() >= 5, 10000);
        QCOMPARE(form->property("service").toString(), QStringLiteral("deepl"));
        QCOMPARE(app.find(form, QStringLiteral("name"))->property("text").toString(), QStringLiteral("DeepL"));
        QObject *save = app.find(form, QStringLiteral("save"));
        QVERIFY(!save->property("enabled").toBool());
        QVERIFY(app.type(app.find(form, QStringLiteral("key")), QStringLiteral("dk:fx")));
        QVERIFY(app.click(save));
        QTRY_COMPARE_WITH_TIMEOUT(app.notice(), QStringLiteral("Added the service DeepL"), 10000);
        QVERIFY(!QJsonDocument(waitFor(app.api()->get(QStringLiteral("/api/providers"))).array()).toJson().contains("dk:fx"));

        // One that needs a model: none is listed before the key is asked,
        // so the list says so, and the model's name is typed.
        QTRY_VERIFY_WITH_TIMEOUT(app.clickable(QStringLiteral("addProvider:") + here), 10000);
        QVERIFY(app.click(QStringLiteral("addProvider:") + here));
        form = app.find(QStringLiteral("providerForm"));
        QTRY_VERIFY_WITH_TIMEOUT(form->property("kinds").toList().size() >= 5, 10000);
        form->setProperty("service", QStringLiteral("anthropic"));
        QObject *model = app.find(form, QStringLiteral("model"));
        QTRY_VERIFY(model && qobject_cast<QQuickItem *>(model)->isVisible());
        QCOMPARE(model->property("count").toInt(), 0);
        QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
        save = app.find(form, QStringLiteral("save"));
        QVERIFY(app.type(app.find(form, QStringLiteral("key")), QStringLiteral("sk-ant-test")));
        QVERIFY(!save->property("enabled").toBool());
        QVERIFY(app.type(model->property("contentItem").value<QObject *>(), QStringLiteral("claude-sonnet-5-5")));
        QTRY_COMPARE(model->property("editText").toString(), QStringLiteral("claude-sonnet-5-5"));
        QTRY_VERIFY(save->property("enabled").toBool());
        QVERIFY(app.click(save));
        QTRY_COMPARE_WITH_TIMEOUT(app.notice(), QStringLiteral("Added the service Anthropic (Claude)"), 10000);
        QVERIFY(QJsonDocument(waitFor(app.api()->get(QStringLiteral("/api/providers"))).array()).toJson().contains("claude-sonnet-5-5"));

        // One of its own, signed with a header.
        QTRY_VERIFY_WITH_TIMEOUT(app.clickable(QStringLiteral("addProvider:") + here), 10000);
        QVERIFY(app.click(QStringLiteral("addProvider:") + here));
        form->setProperty("service", QStringLiteral("own"));
        QVERIFY(app.type(app.find(form, QStringLiteral("name")), QStringLiteral("Echo")));
        QVERIFY(app.type(app.find(form, QStringLiteral("url")), QStringLiteral("https://mt.example.org/translate")));
        QVERIFY(app.type(app.find(form, QStringLiteral("headerName")), QStringLiteral("Authorization")));
        QVERIFY(app.type(app.find(form, QStringLiteral("headerValue")), QStringLiteral("Bearer k1")));
        QVERIFY(app.click(app.find(form, QStringLiteral("save"))));
        QTRY_COMPARE_WITH_TIMEOUT(app.notice(), QStringLiteral("Added the service Echo"), 10000);
        const QJsonArray listed = waitFor(app.api()->get(QStringLiteral("/api/providers"))).array();
        QCOMPARE(listed.size(), 3);
        QVERIFY(!QJsonDocument(listed).toJson().contains("k1"));

        // A grammar service.
        QTRY_VERIFY_WITH_TIMEOUT(app.clickable(QStringLiteral("addChecker:") + here), 10000);
        QVERIFY(app.click(QStringLiteral("addChecker:") + here));
        QObject *checker = app.find(QStringLiteral("checkerForm"));
        QVERIFY(app.type(app.find(checker, QStringLiteral("name")), QStringLiteral("Checker")));
        QVERIFY(app.type(app.find(checker, QStringLiteral("url")), QStringLiteral("https://grammar.example.org/v2/check")));
        QVERIFY(app.click(app.find(checker, QStringLiteral("save"))));
        QTRY_COMPARE_WITH_TIMEOUT(app.notice(), QStringLiteral("Added the service Checker"), 10000);
        QString kinds;
        for (const QJsonValue &v : waitFor(app.api()->get(QStringLiteral("/api/providers"))).array())
            kinds += v.toObject().value("name").toString() + QLatin1Char('=') + v.toObject().value("kind").toString() + QLatin1Char(' ');
        QCOMPARE(kinds, QStringLiteral("Anthropic (Claude)=translate Checker=check DeepL=translate Echo=translate "));

        // An access token for a program.
        const int before = int(waitFor(app.api()->get(QStringLiteral("/api/me/tokens"))).array().size());
        QVERIFY(!app.click(QStringLiteral("makeToken:") + here));
        QVERIFY(app.type(QStringLiteral("tokenName:") + here, QStringLiteral("My assistant")));
        QVERIFY(app.click(QStringLiteral("makeToken:") + here));
        QTRY_COMPARE_WITH_TIMEOUT(int(waitFor(app.api()->get(QStringLiteral("/api/me/tokens"))).array().size()), before + 1, 10000);
        QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
    }

    // Light, dark and the system's setting, chosen in Settings: shown at
    // once, kept, and the choice of the system brings back what it is set to.
    void appearanceChosen()
    {
        TestCore core;
        QmlApp app(&core.launcher);
        QString why;
        QVERIFY2(app.start(&why), qPrintable(why));
        app.show(QStringLiteral("settings"));

        QVERIFY(app.click(QStringLiteral("appearance:dark")));
        QTRY_VERIFY(app.backend.dark());
        QTRY_COMPARE(app.window->color(), QColor(QStringLiteral("#14171c")));
        QCOMPARE(QSettings().value(QStringLiteral("interface/appearance")).toString(), QStringLiteral("dark"));
        QVERIFY(app.get(QStringLiteral("appearance:dark"), "checked").toBool());
        QVERIFY(!app.get(QStringLiteral("appearance:system"), "checked").toBool());
        QCOMPARE(app.get(QStringLiteral("appearance:system"), "description").toString(), QStringLiteral("Light or dark, as the system is set."));
        QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));

        QVERIFY(app.click(QStringLiteral("appearance:light")));
        QTRY_VERIFY(!app.backend.dark());
        QTRY_COMPARE(app.window->color(), QColor(QStringLiteral("#f3f5f8")));
        QCOMPARE(QSettings().value(QStringLiteral("interface/appearance")).toString(), QStringLiteral("light"));

        QVERIFY(app.click(QStringLiteral("appearance:system")));
        QTRY_VERIFY(app.get(QStringLiteral("appearance:system"), "checked").toBool());
        QVERIFY(!QSettings().contains(QStringLiteral("interface/appearance")));
        const bool dark = app.backend.dark();
        QCOMPARE(app.window->color(), QColor(dark ? QStringLiteral("#14171c") : QStringLiteral("#f3f5f8")));
        QCOMPARE(app.get(QStringLiteral("appearance:system"), "description").toString(),
                 dark ? QStringLiteral("Dark now, as the system is set.") : QStringLiteral("Light now, as the system is set."));

        // More contrast: black on white, white on black in dark, also in
        // what the C++ side draws (tags and marks in segments).
        QVERIFY(app.click(QStringLiteral("appearance:light")));
        QVERIFY(app.click(QStringLiteral("contrast")));
        QTRY_VERIFY(app.backend.contrast());
        QCOMPARE(QSettings().value(QStringLiteral("interface/contrast")).toString(), QStringLiteral("on"));
        QTRY_COMPARE(app.window->color(), QColor(QStringLiteral("#ffffff")));
        QCOMPARE(Theme::color("text"), QColor(QStringLiteral("#000000")));
        QVERIFY(app.get(QStringLiteral("contrast"), "checked").toBool());
        QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
        app.shot(QStringLiteral("contrast-light"));
        QVERIFY(app.click(QStringLiteral("appearance:dark")));
        QTRY_COMPARE(app.window->color(), QColor(QStringLiteral("#000000")));
        QCOMPARE(Theme::color("text"), QColor(QStringLiteral("#ffffff")));
        app.shot(QStringLiteral("contrast-dark"));
        QVERIFY(app.click(QStringLiteral("contrast")));
        QTRY_VERIFY(!app.backend.contrast());
        QCOMPARE(QSettings().value(QStringLiteral("interface/contrast")).toString(), QStringLiteral("off"));
        QTRY_COMPARE(app.window->color(), QColor(QStringLiteral("#14171c")));
        QSettings().remove(QStringLiteral("interface/contrast"));
        QSettings().remove(QStringLiteral("interface/appearance"));
    }

    void newVersions()
    {
        QVERIFY(UpdateCheck::isNewer(QStringLiteral("0.10.0"), QStringLiteral("0.9.3")));
        QVERIFY(UpdateCheck::isNewer(QStringLiteral("1.0.0"), QStringLiteral("0.6.2")));
        QVERIFY(!UpdateCheck::isNewer(QStringLiteral("0.6.2"), QStringLiteral("0.6.2")));
        QVERIFY(!UpdateCheck::isNewer(QStringLiteral("0.6.1"), QStringLiteral("0.6.2")));
        QVERIFY(!UpdateCheck::isNewer(QStringLiteral("1.0.0-rc.1"), QStringLiteral("0.6.2")));
        QVERIFY(!UpdateCheck::isNewer(QStringLiteral("1.0.0"), QString()));

        // What interlinea.dev answers, here from a file.
        const QString latest = m_tmp.filePath(QStringLiteral("latest.json"));
        const auto write = [&latest](const QByteArray &bytes) {
            QFile f(latest);
            QVERIFY(f.open(QIODevice::WriteOnly | QIODevice::Truncate));
            f.write(bytes);
        };
        const auto answer = [&write](const QJsonObject &json) { write(QJsonDocument(json).toJson()); };
        answer({{"version", "0.7.0"}, {"date", "2026-12-20"}, {"notes", "https://github.com/4nonX/interlinea/releases/tag/v0.7.0"}, {"download", "https://interlinea.dev/#download"}});
        qunsetenv("INTERLINEA_UPDATES");
        qputenv("INTERLINEA_UPDATES_URL", QUrl::fromLocalFile(latest).toString().toUtf8());
        const QString version = QCoreApplication::applicationVersion();
        QCoreApplication::setApplicationVersion(QStringLiteral("0.6.2"));
        for (const QString &k : QSettings().allKeys())
            if (k.startsWith(QLatin1String("updates/")))
                QSettings().remove(k);

        {
            TestCore core;
            QmlApp app(&core.launcher);
            QString why;
            QVERIFY2(app.start(&why), qPrintable(why));
            auto *updates = qobject_cast<UpdateCheck *>(app.backend.updates());
            QVERIFY(updates);

            // Asked once, before anything is sent.
            QTRY_VERIFY(app.get(QStringLiteral("askUpdates"), "visible").toBool());
            QVERIFY(!app.get(QStringLiteral("newVersion"), "visible").toBool());
            QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
            QVERIFY(app.click(QStringLiteral("updatesOn")));
            QTRY_VERIFY(!app.get(QStringLiteral("askUpdates"), "visible").toBool());
            QCOMPARE(QSettings().value(QStringLiteral("updates/check")).toString(), QStringLiteral("on"));

            // A newer version: said at the top, with where to get it.
            QTRY_VERIFY_WITH_TIMEOUT(app.get(QStringLiteral("newVersion"), "visible").toBool(), 10000);
            QCOMPARE(app.get(QStringLiteral("newVersion"), "text").toString(), QStringLiteral("Interlinea 0.7.0 is out. This is 0.6.2."));
            QCOMPARE(updates->download(), QStringLiteral("https://interlinea.dev/#download"));
            QVERIFY(app.clickable(QStringLiteral("getNewVersion")));
            QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
            app.shot(QStringLiteral("new-version"));

            // Put aside, it is not said again; Settings still says it.
            QVERIFY(app.click(QStringLiteral("laterNewVersion")));
            QTRY_VERIFY(!app.get(QStringLiteral("newVersion"), "visible").toBool());
            app.show(QStringLiteral("settings"));
            QTRY_VERIFY(app.get(QStringLiteral("updatesCheck"), "checked").toBool());
            QCOMPARE(app.get(QStringLiteral("updatesState"), "text").toString(), QStringLiteral("Interlinea 0.7.0 is out."));

            // An answer that names no version is a problem, said in Settings.
            write("<html>not here</html>");
            QVERIFY(app.click(QStringLiteral("checkUpdates")));
            QTRY_COMPARE(app.get(QStringLiteral("updatesState"), "text").toString(),
                         QStringLiteral("The newest version could not be found out: the answer did not name one."));

            // The same version as this one.
            answer({{"version", "0.6.2"}, {"notes", "javascript:alert(1)"}, {"download", "http://example.com/x"}});
            QVERIFY(app.click(QStringLiteral("checkUpdates")));
            QTRY_COMPARE(app.get(QStringLiteral("updatesState"), "text").toString(), QStringLiteral("This is the newest version."));
            // Only web addresses over HTTPS are kept to be opened.
            QCOMPARE(updates->notes(), QString());
            QCOMPARE(updates->download(), QString());
            QVERIFY(!app.get(QStringLiteral("newVersion"), "visible").toBool());

            // Turned off, nothing more is asked or shown.
            answer({{"version", "0.8.0"}});
            QVERIFY(app.click(QStringLiteral("updatesCheck")));
            QTRY_COMPARE(QSettings().value(QStringLiteral("updates/check")).toString(), QStringLiteral("off"));
            updates->checkNow();
            QTest::qWait(300);
            QCOMPARE(updates->latest(), QStringLiteral("0.6.2"));
            QVERIFY(!app.get(QStringLiteral("askUpdates"), "visible").toBool());
            QVERIFY(!app.get(QStringLiteral("newVersion"), "visible").toBool());
            QVERIFY2(layoutProblems(app.window).isEmpty(), qPrintable(layoutProblems(app.window)));
        }
        QCoreApplication::setApplicationVersion(version);
        qunsetenv("INTERLINEA_UPDATES_URL");
        qputenv("INTERLINEA_UPDATES", "off");
    }

    void coreFailureShown()
    {
        QTemporaryDir dir;
        CoreLauncher launcher(dir.filePath(QStringLiteral("no-core")), dir.filePath(QStringLiteral("data")), QStringLiteral("x"));
        QmlApp app(&launcher);
        QString why;
        QVERIFY(!app.start(&why));
        QVERIFY(app.window);
        // Every page says so, over it, with a way to try again.
        QTRY_VERIFY(app.get(QStringLiteral("coreProblem"), "visible").toBool());
        QVERIFY(app.get(QStringLiteral("coreProblem"), "text").toString().startsWith(QStringLiteral("Work on this computer can't be opened: ")));
    }

private:
    QTemporaryDir m_tmp;
};

QTEST_MAIN(TestUi)
#include "tst_ui.moc"
