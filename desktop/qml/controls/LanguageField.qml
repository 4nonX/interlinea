import QtQuick
import Interlinea

// A choice of language: the common ones by name, and any other typed as a
// tag (BCP 47). language is the tag chosen, empty while none fits.
ComboBox {
    id: box
    property string language: ""
    placeholder: qsTr("Choose the language")
    editable: true
    model: Backend.commonLanguages()
    textRole: "label"
    valueRole: "code"
    function pick(tag) {
        language = tag
        const i = indexOfValue(tag)
        currentIndex = i
        if (i < 0) editText = tag
    }
    // What shows is the language chosen, or nothing: a combo box would
    // take the first of a new list by itself.
    function settle() {
        if (language) { if (currentValue !== language) pick(language) }
        else if (currentIndex !== -1 || editText !== "") { currentIndex = -1; editText = "" }
    }
    Component.onCompleted: settle()
    onCountChanged: Qt.callLater(settle)
    onModelChanged: Qt.callLater(settle)
    onActivated: i => language = model[i].code
    onAccepted: language = Backend.normalizeLanguage(editText)
    // A name from the list, or a tag typed.
    function typed(text) {
        const t = text.trim()
        const hit = model.find(l => l.label === t)
        language = hit ? hit.code : Backend.normalizeLanguage(t)
    }
    onTextEdited: text => typed(text)
}
