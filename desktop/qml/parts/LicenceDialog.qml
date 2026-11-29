import QtQuick
import QtQuick.Layouts
import Interlinea

// The licence Interlinea comes under, in full, as the program carries it.
Dialog {
    id: licenceDialog
    title: qsTr("GNU Affero General Public License, version 3")
    wide: true
    TextArea {
        Layout.fillWidth: true
        implicitHeight: 420
        text: licenceDialog.visible ? Backend.licence() : ""
        area.readOnly: true
        Accessible.name: qsTr("The licence")
    }
    buttons: Button { kind: "primary"; text: qsTr("Close"); onClicked: licenceDialog.close() }
}
