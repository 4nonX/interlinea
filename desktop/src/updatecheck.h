#pragma once

#include <QObject>
#include <QString>
#include <QTimer>

class QNetworkAccessManager;

// Whether a newer version of Interlinea is out. Asked of interlinea.dev
// (latest.json, written when the site is built for a release) at most once
// a day, and only once the person has said yes: the request carries
// nothing about them or their work. INTERLINEA_UPDATES_URL names another
// address (a file: URL in the tests); INTERLINEA_UPDATES=off turns it off
// and keeps the question from being asked, as the tests of other parts do.
class UpdateCheck : public QObject {
    Q_OBJECT
    // "on", "off", or empty while the person has not been asked.
    Q_PROPERTY(QString choice READ choice WRITE setChoice NOTIFY changed)
    // Whether to ask: not asked yet, and not turned off for this run.
    Q_PROPERTY(bool asking READ asking NOTIFY changed)
    // The newest version found, its notes and where to download it.
    Q_PROPERTY(QString latest READ latest NOTIFY changed)
    Q_PROPERTY(QString notes READ notes NOTIFY changed)
    Q_PROPERTY(QString download READ download NOTIFY changed)
    // A version newer than this one is out and has not been put aside.
    Q_PROPERTY(bool newer READ newer NOTIFY changed)
    // The newest version found is newer than this one, put aside or not.
    Q_PROPERTY(bool behind READ behind NOTIFY changed)
    // The last check failed: what went wrong, for Settings.
    Q_PROPERTY(QString problem READ problem NOTIFY changed)
    Q_PROPERTY(bool checking READ checking NOTIFY changed)
public:
    explicit UpdateCheck(QObject *parent = nullptr);

    QString choice() const;
    void setChoice(const QString &choice);
    bool asking() const;
    QString latest() const;
    QString notes() const;
    QString download() const;
    bool newer() const;
    bool behind() const;
    QString problem() const { return m_problem; }
    bool checking() const { return m_checking; }

    // Checks now if the person said yes and the last check is a day old;
    // then again each day the app stays open.
    void start();
    // Checks now, however recent the last check.
    Q_INVOKABLE void checkNow();
    // Puts the version found aside: it is not shown again, a newer one is.
    Q_INVOKABLE void dismiss();

    // Whether version a is newer than version b ("0.10.0" than "0.9.3").
    static bool isNewer(const QString &a, const QString &b);

signals:
    void changed();

private:
    bool disabled() const;
    void fetch();

    QNetworkAccessManager *m_net = nullptr;
    QTimer m_daily;
    QString m_problem;
    bool m_checking = false;
};
