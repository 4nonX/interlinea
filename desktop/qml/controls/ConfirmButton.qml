import QtQuick
import QtQuick.Templates as T
import Interlinea

// The web's ConfirmButton: a quiet button that asks before it acts.
// Pressed, it shows the question in red with the confirming button and
// Cancel in its place; danger: false makes the step the page's main
// button instead. Where its place has no room for them (a cell of a
// table, the edge of the window), the question opens in a popup at the
// button, so that what answers it is never cut off. With refusal set, the
// button says why the step cannot be taken instead of asking.
Item {
    id: confirm
    property string text
    property string question
    property string action: text
    property string iconName: ""
    property bool small: true
    property bool danger: true
    property bool available: true
    property string accessibleName: text
    // Why the step cannot be taken now (the only file a project has to
    // translate): said instead of the question, with OK.
    property string refusal: ""
    // false asks in the popup always: where the place is a cell of a
    // table, whose column the question would widen while it shows.
    property bool inline: true
    // Asking, in its place or in the popup.
    readonly property bool asking: inPlace || pop.opened
    property bool inPlace: false
    signal confirmed()
    implicitWidth: inPlace ? askRow.implicitWidth : button.implicitWidth
    implicitHeight: inPlace ? askRow.implicitHeight : button.implicitHeight

    function ask() {
        // A refusal is a sentence or two: it is said beside the button.
        if (!inline || refusal !== "") {
            pop.open()
            return
        }
        inPlace = true
        Qt.callLater(fitOrPop)
    }
    function stop() {
        inPlace = false
        pop.close()
        button.forceActiveFocus()
    }
    function take() {
        inPlace = false
        pop.close()
        confirm.confirmed()
    }
    // Whether an item stands whole in the window and inside every part
    // around it that cuts off what runs out of it.
    function whole(it) {
        if (!it || !it.visible || !it.Window.window) return false
        const r = it.mapToItem(null, 0, 0, it.width, it.height)
        const win = it.Window.window
        if (r.x < 0 || r.y < 0 || r.x + r.width > win.width + 0.5 || r.y + r.height > win.height + 0.5) return false
        for (let p = it.parent; p; p = p.parent) {
            if (!p.clip) continue
            const c = p.mapToItem(null, 0, 0, p.width, p.height)
            if (r.x < c.x - 0.5 || r.y < c.y - 0.5 || r.x + r.width > c.x + c.width + 0.5 || r.y + r.height > c.y + c.height + 0.5) return false
        }
        return true
    }
    function fitOrPop() {
        if (!inPlace) return
        if (whole(placeText) && whole(placeCancel) && (refusal !== "" || whole(placeYes)) && !placeText.truncated) {
            (refusal !== "" ? placeCancel : placeYes).forceActiveFocus()
            return
        }
        inPlace = false
        pop.open()
    }

    Button {
        id: button
        visible: !confirm.inPlace
        text: confirm.text
        iconName: confirm.iconName
        kind: "quiet"
        small: confirm.small
        enabled: confirm.available
        Accessible.name: confirm.accessibleName
        onClicked: confirm.ask()
    }
    Row {
        id: askRow
        visible: confirm.inPlace
        spacing: Theme.s1
        Txt {
            id: placeText
            anchors.verticalCenter: parent.verticalCenter
            text: confirm.refusal || confirm.question
            color: confirm.danger && confirm.refusal === "" ? Theme.danger : Theme.text
            wrapMode: Text.NoWrap
            font.pixelSize: confirm.small ? Theme.small : Theme.body
            width: Math.min(implicitWidth, 520)
            elide: Text.ElideRight
        }
        Button {
            id: placeYes
            objectName: "confirmYesHere"
            visible: confirm.refusal === ""
            text: confirm.action
            kind: confirm.danger ? "danger" : "primary"
            small: true
            Accessible.description: confirm.question
            onClicked: confirm.take()
        }
        Button {
            id: placeCancel
            objectName: "confirmCancelHere"
            text: confirm.refusal !== "" ? qsTr("OK") : qsTr("Cancel")
            kind: "quiet"
            small: true
            onClicked: confirm.stop()
        }
    }

    // The question where its place has no room, or where it must not
    // widen it: under the button, or above it near the bottom of the
    // window, its right edge at the button's.
    T.Popup {
        id: pop
        objectName: "confirmPopup"
        parent: button
        readonly property int gap: 4
        // A Templates popup has no size of its own: its content's.
        implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
        implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)
        padding: Theme.s3
        modal: false
        focus: true
        closePolicy: T.Popup.CloseOnEscape | T.Popup.CloseOnPressOutside
        function place() {
            const win = button.Window.window
            const h = implicitHeight
            const below = !win || button.mapToItem(null, 0, button.height).y + gap + h <= win.height - 8
            y = below ? button.height + gap : -h - gap
            // Its right edge at the button's, kept 8 px inside the window.
            let at = button.mapToItem(null, button.width - implicitWidth, 0).x
            if (win)
                at = Math.min(at, win.width - 8 - implicitWidth)
            x = button.mapFromItem(null, Math.max(8, at), 0).x
        }
        // Its size is known only once its content is laid out, which may
        // be after it is about to show: placed again whenever it changes.
        onAboutToShow: place()
        onImplicitWidthChanged: place()
        onImplicitHeightChanged: place()
        onOpened: {
            place()
            const answer = confirm.refusal !== "" ? popCancel : popYes
            answer.forceActiveFocus()
        }
        contentItem: Column {
            spacing: Theme.s2
            Txt {
                text: confirm.refusal || confirm.question
                color: confirm.danger && confirm.refusal === "" ? Theme.danger : Theme.text
                font.pixelSize: confirm.small ? Theme.small : Theme.body
                wrapMode: Text.Wrap
                width: Math.min(implicitWidth, 340)
            }
            Row {
                spacing: Theme.s1
                Button {
                    id: popYes
                    objectName: "confirmYes"
                    visible: confirm.refusal === ""
                    text: confirm.action
                    kind: confirm.danger ? "danger" : "primary"
                    small: true
                    Accessible.description: confirm.question
                    onClicked: confirm.take()
                }
                Button {
                    id: popCancel
                    objectName: "confirmCancel"
                    text: confirm.refusal !== "" ? qsTr("OK") : qsTr("Cancel")
                    kind: "quiet"
                    small: true
                    onClicked: confirm.stop()
                }
            }
        }
        background: PopupSurface {}
    }
}
