import QtQuick
import QtQuick.Layouts
import Interlinea

// Help, About Interlinea: which version this is, its core's, the licence
// and where the source is.
Dialog {
    id: about
    title: qsTr("About Interlinea")
    RowLayout {
        Layout.fillWidth: true
        spacing: Theme.s3
        BrandMark { Layout.alignment: Qt.AlignTop }
        ColumnLayout {
            Layout.fillWidth: true
            spacing: Theme.s1
            Txt {
                Layout.fillWidth: true
                objectName: "aboutVersion"
                font.weight: 600
                text: Fmt.fill(qsTr("Interlinea {version}"), { version: Backend.version })
            }
            Txt {
                Layout.fillWidth: true
                visible: !!(Backend.local || {}).serverVersion
                role: "muted"
                text: Fmt.fill(qsTr("Core {version}."), { version: (Backend.local || {}).serverVersion || "" })
            }
            Txt {
                Layout.fillWidth: true
                role: "muted"
                text: qsTr("Open source: a translation workspace with its editor, terminology, memories and projects.")
            }
        }
    }
    Txt {
        Layout.fillWidth: true
        text: qsTr("Interlinea is free software under the GNU Affero General Public License, version 3: you may use it, pass it on and change it under the terms of that licence. It comes without warranty.")
    }
    Txt {
        Layout.fillWidth: true
        role: "muted"
        text: qsTr("Copyright © 2026 Dan Dreßen.")
    }
    buttons: [
        Button { objectName: "aboutLicence"; text: qsTr("Read the licence"); onClicked: licence.open() },
        Button { text: qsTr("Source code"); onClicked: Qt.openUrlExternally("https://github.com/4nonX/interlinea") },
        Button { kind: "primary"; text: qsTr("Close"); onClicked: about.close() }
    ]
    LicenceDialog { id: licence; objectName: "aboutLicenceText" }
}
