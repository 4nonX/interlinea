import QtQuick
import QtQuick.Templates as T
import Interlinea

// A tip in the text colour on the surface's inverse, after a short wait.
// It stands above what it tells of, below where there is no room above,
// beside it where there is none below, and never on it: a tip is a popup,
// which takes the press under it, so a tip over its button would take
// the click meant for the button (the layout check of the tests holds
// every tip to this). at: a point of its parent it tells of, such as the
// pointer's on a board; without it, the parent as a whole.
T.ToolTip {
    id: control
    property var at: null
    readonly property int gap: 6
    // Its size, from its text: the template gives it none, which left a
    // tip 0 by 0 with its text spilt, without a ground, over what is
    // under it. Long ones wrap at maxWidth.
    readonly property int maxWidth: 360
    implicitWidth: Math.min(maxWidth, Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding))
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)
    delay: 500
    margins: 4
    padding: 6
    leftPadding: 8
    rightPadding: 8
    font.family: Theme.font
    font.pixelSize: Theme.tiny
    // Where it goes, in its parent: centred over its point, the part of
    // its parent it tells of left free. (A closed popup reads 0 for its
    // x and y, so the tests ask this, not them.)
    function spot() {
        const w = implicitWidth, h = implicitHeight
        if (!parent) return Qt.rect(0, 0, w, h)
        // The window, as the overlay of the popups spans it.
        const win = T.Overlay.overlay
        const px = control.at ? control.at.x : parent.width / 2
        const top = control.at ? control.at.y - 10 : 0
        const bottom = control.at ? control.at.y + 18 : parent.height
        const sceneTop = parent.mapToItem(null, 0, top).y
        const sceneBottom = parent.mapToItem(null, 0, bottom).y
        const roomAbove = sceneTop - h - gap >= margins
        const roomBelow = !win || sceneBottom + gap + h <= win.height - margins
        if (roomAbove || roomBelow)
            return Qt.rect(Math.round(px - w / 2), roomAbove ? top - h - gap : bottom + gap, w, h)
        // Neither: beside it, on the side with room.
        const left = control.at ? px - 16 : 0
        const rightEdge = control.at ? px + 16 : parent.width
        const right = !win || parent.mapToItem(null, rightEdge, 0).x + gap + w <= win.width - margins
        return Qt.rect(right ? rightEdge + gap : left - w - gap, Math.round((top + bottom) / 2 - h / 2), w, h)
    }
    function place() {
        const r = spot()
        x = r.x
        y = r.y
    }
    Component.onCompleted: place()
    onAboutToShow: place()
    onAtChanged: if (visible) place()
    onImplicitWidthChanged: if (visible) place()
    onImplicitHeightChanged: if (visible) place()
    contentItem: Text {
        text: control.text
        color: Theme.dark ? Theme.text : "#ffffff"
        font: control.font
        wrapMode: Text.Wrap
    }
    background: Rectangle {
        radius: 4
        color: Theme.dark ? "#3a424e" : "#1f2630"
    }
}
