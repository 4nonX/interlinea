#include "updatecheck.h"

#include <QCoreApplication>
#include <QDateTime>
#include <QJsonDocument>
#include <QJsonObject>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QNetworkRequest>
#include <QRegularExpression>
#include <QSettings>
#include <QUrl>
#include <QVersionNumber>

namespace {

const char *const keyChoice = "updates/check";
const char *const keyLast = "updates/lastCheck";
const char *const keyLatest = "updates/latest";
const char *const keyNotes = "updates/notes";
const char *const keyDownload = "updates/download";
const char *const keyDismissed = "updates/dismissed";

QString setting(const char *key)
{
    return QSettings().value(QLatin1String(key)).toString();
}

QUrl source()
{
    const QString forced = qEnvironmentVariable("INTERLINEA_UPDATES_URL");
    return QUrl(forced.isEmpty() ? QStringLiteral("https://interlinea.dev/latest.json") : forced);
}

// Only a web address is opened from what the answer says.
QString webLink(const QJsonValue &v)
{
    const QUrl u(v.toString());
    return u.isValid() && u.scheme() == QLatin1String("https") ? u.toString() : QString();
}

} // namespace

UpdateCheck::UpdateCheck(QObject *parent)
    : QObject(parent)
{
    m_daily.setInterval(24 * 60 * 60 * 1000);
    connect(&m_daily, &QTimer::timeout, this, &UpdateCheck::fetch);
}

bool UpdateCheck::disabled() const
{
    return qEnvironmentVariable("INTERLINEA_UPDATES") == QLatin1String("off");
}

QString UpdateCheck::choice() const
{
    const QString c = setting(keyChoice);
    return c == QLatin1String("on") || c == QLatin1String("off") ? c : QString();
}

void UpdateCheck::setChoice(const QString &c)
{
    if (c != QLatin1String("on") && c != QLatin1String("off"))
        return;
    if (c == choice())
        return;
    QSettings().setValue(QLatin1String(keyChoice), c);
    if (c == QLatin1String("off")) {
        m_daily.stop();
        m_problem.clear();
    }
    emit changed();
    if (c == QLatin1String("on"))
        checkNow();
}

bool UpdateCheck::asking() const
{
    return !disabled() && choice().isEmpty();
}

QString UpdateCheck::latest() const
{
    return setting(keyLatest);
}

QString UpdateCheck::notes() const
{
    return setting(keyNotes);
}

QString UpdateCheck::download() const
{
    return setting(keyDownload);
}

bool UpdateCheck::newer() const
{
    if (disabled() || choice() != QLatin1String("on"))
        return false;
    const QString found = latest();
    return isNewer(found, QCoreApplication::applicationVersion()) && found != setting(keyDismissed);
}

bool UpdateCheck::behind() const
{
    return isNewer(latest(), QCoreApplication::applicationVersion());
}

bool UpdateCheck::isNewer(const QString &a, const QString &b)
{
    static const QRegularExpression release(QStringLiteral("^\\d+\\.\\d+\\.\\d+$"));
    if (!release.match(a).hasMatch())
        return false;
    // A build without a release version (a developer's) is never told.
    const QVersionNumber mine = QVersionNumber::fromString(b);
    if (mine.isNull())
        return false;
    return QVersionNumber::compare(QVersionNumber::fromString(a), mine) > 0;
}

void UpdateCheck::start()
{
    if (disabled() || choice() != QLatin1String("on"))
        return;
    const QDateTime last = QDateTime::fromString(setting(keyLast), Qt::ISODate);
    if (!last.isValid() || last.secsTo(QDateTime::currentDateTimeUtc()) >= 24 * 60 * 60)
        fetch();
    m_daily.start();
}

void UpdateCheck::checkNow()
{
    if (disabled() || choice() != QLatin1String("on"))
        return;
    fetch();
    m_daily.start();
}

void UpdateCheck::dismiss()
{
    QSettings().setValue(QLatin1String(keyDismissed), latest());
    emit changed();
}

void UpdateCheck::fetch()
{
    if (m_checking)
        return;
    if (!m_net)
        m_net = new QNetworkAccessManager(this);
    m_checking = true;
    emit changed();
    QNetworkRequest req(source());
    req.setHeader(QNetworkRequest::UserAgentHeader, QStringLiteral("Interlinea"));
    req.setTransferTimeout(15000);
    QNetworkReply *reply = m_net->get(req);
    connect(reply, &QNetworkReply::finished, this, [this, reply] {
        reply->deleteLater();
        m_checking = false;
        const QByteArray body = reply->readAll();
        if (reply->error() != QNetworkReply::NoError) {
            m_problem = tr("The newest version could not be found out: %1").arg(reply->errorString());
            emit changed();
            return;
        }
        const QJsonObject o = QJsonDocument::fromJson(body).object();
        const QString version = o.value(QStringLiteral("version")).toString();
        static const QRegularExpression release(QStringLiteral("^\\d+\\.\\d+\\.\\d+$"));
        if (!release.match(version).hasMatch()) {
            m_problem = tr("The newest version could not be found out: the answer did not name one.");
            emit changed();
            return;
        }
        m_problem.clear();
        QSettings s;
        s.setValue(QLatin1String(keyLast), QDateTime::currentDateTimeUtc().toString(Qt::ISODate));
        s.setValue(QLatin1String(keyLatest), version);
        s.setValue(QLatin1String(keyNotes), webLink(o.value(QStringLiteral("notes"))));
        s.setValue(QLatin1String(keyDownload), webLink(o.value(QStringLiteral("download"))));
        emit changed();
    });
}
