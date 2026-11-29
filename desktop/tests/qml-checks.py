#!/usr/bin/env python3
"""Checks of the desktop app's QML that its tests cannot see.

1. Names of parts (ids) that a property hides where they are used.

In QML a name in a binding or a handler is looked up among the ids of
the file, but code inside a repeated row (the delegate of a Repeater or
a ListView, or a Component's own) runs in a context of its own, whose
top object's properties come first. So an id named like a property
of one of those is not the part it names there: in FieldTable.qml the
table was "table", a row of a Table has a property "table" (the Table),
and every button of a row reached the wrong one, doing nothing.

2. Scroll views with a scroll bar of the style: a style's bar is there,
only not drawn, while there is nothing to scroll, and takes the clicks
along its edge (the last check box of a dialog took none on macOS).
Each ScrollView sets both bars to the app's own ScrollBar, which is not
there at all while it is not needed.

Run from the repository: exits 1, naming each place, when there is one.
"""
import glob
import os
import re
import sys

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "qml")

# Properties every item, control or popup of Qt has, that an id could hide behind.
QT_ITEM = set("""parent x y z width height visible enabled opacity clip data children resources
state states transitions focus activeFocus anchors scale rotation layer implicitWidth implicitHeight
baselineOffset antialiasing smooth containmentMask transform transformOrigin""".split())
QT_BY_TYPE = {
    "Text": {"text", "color", "font", "elide", "wrapMode", "lineCount"},
    "Txt": {"text", "color", "font", "elide", "wrapMode", "role"},
    "Repeater": {"model", "delegate", "count"},
    "ListView": {"model", "delegate", "count", "currentIndex", "currentItem", "header", "footer", "section"},
    "Flickable": {"contentX", "contentY", "contentWidth", "contentHeight", "contentItem"},
    "MouseArea": {"pressed", "containsMouse", "mouseX", "mouseY", "drag"},
}
CONTROL = {"text", "font", "contentItem", "background", "padding", "hovered", "pressed", "down",
           "checked", "checkable", "icon", "action", "palette", "locale"}

def strip(s):
    s = re.sub(r"//[^\n]*", "", s)
    s = re.sub(r"/\*.*?\*/", "", s, flags=re.S)
    return re.sub(r'"(?:\\.|[^"\\])*"', '""', s)

def declared(text):
    names = set(re.findall(r"^\s*(?:readonly\s+|required\s+|default\s+)*property\s+[\w<>.]+\s+(\w+)", text, re.M))
    names |= set(re.findall(r"^\s*function\s+(\w+)", text, re.M))
    names |= set(re.findall(r"^\s*signal\s+(\w+)", text, re.M))
    return names

class Obj:
    def __init__(self, typ, parent, delegate):
        self.type, self.parent, self.delegate = typ, parent, delegate
        self.ids, self.own, self.kids = set(), [], []

def parse(text):
    root = Obj("<file>", None, False)
    cur, i = root, 0
    token = re.compile(r"(?:(delegate|header|footer|\w+)\s*:\s*)?(?<![\w.])([A-Z][\w.]*)\s*\{|[{}]")
    depth_stack = []  # for plain braces inside code
    while i < len(text):
        m = token.search(text, i)
        if not m:
            cur.own.append(text[i:])
            break
        cur.own.append(text[i:m.start()])
        if m.group(2):
            key, typ = m.group(1), m.group(2).split(".")[-1]
            isdel = key == "delegate" or cur.type in ("Repeater", "ListView", "GridView", "Instantiator") and key is None or cur.type == "Component"
            o = Obj(typ, cur, isdel)
            cur.kids.append(o)
            depth_stack.append(("obj", cur))
            cur = o
        elif m.group(0) == "{":
            depth_stack.append(("code", None))
            cur.own.append("{")
        else:
            if not depth_stack:
                break
            kind, back = depth_stack.pop()
            if kind == "obj":
                cur = back
            else:
                cur.own.append("}")
        i = m.end()
    def ids(o):
        o.ids = set(re.findall(r"\bid:\s*(\w+)", "".join(o.own)))
        for k in o.kids:
            ids(k)
    ids(root)
    return root

def main():
    files = sorted(glob.glob(os.path.join(ROOT, "**", "*.qml"), recursive=True))
    props = {}
    for f in files:
        props[os.path.basename(f)[:-4]] = declared(strip(open(f, encoding="utf-8").read()))
    def of(typ):
        return props.get(typ, set()) | QT_ITEM | QT_BY_TYPE.get(typ, set())
    found = []
    for f in files:
        text = strip(open(f, encoding="utf-8").read())
        root = parse(text)
        everyid = {}
        def collect(o):
            for i in o.ids:
                everyid[i] = o
            for k in o.kids:
                collect(k)
        collect(root)
        def walk(o):
            own = "".join(o.own)
            # Names read here: not after a dot, not a property being set (name: ...).
            used = set(re.findall(r"(?<![\w.$])([a-z_]\w*)\b(?!\s*:(?!:))", own)) & set(everyid)
            for name in used:
                owner = everyid[name]
                where = []
                p = o
                while p is not None:
                    # Up to the object the id names, each delegate's top hides it.
                    if p is owner or (owner is not None and is_within(owner, p) and p is not o):
                        break
                    if p.delegate and name in of(p.type):
                        where.append(p.type + " (the top of a repeated row)")
                    p = p.parent
                if where:
                    found.append(f"{os.path.relpath(f, ROOT)}: \"{name}\" names the part with that id, but in {o.type} it is the property of {', '.join(where)}")
            for k in o.kids:
                walk(k)
        walk(root)
    # 2. Every ScrollView sets both of its bars to the app's ScrollBar.
    for f in files:
        text = strip(open(f, encoding="utf-8").read())
        for m in re.finditer(r"(?<![\w.])(?:\w+\.)?ScrollView\s*\{", text):
            depth, i = 1, m.end()
            while depth and i < len(text):
                depth += {"{": 1, "}": -1}.get(text[i], 0)
                i += 1
            block = text[m.end():i]
            line = text.count("\n", 0, m.start()) + 1
            for side in ("vertical", "horizontal"):
                if not re.search(r"ScrollBar\.%s\s*:\s*ScrollBar\s*\{" % side, block):
                    found.append(f"{os.path.relpath(f, ROOT)}:{line}: a ScrollView keeps the style's {side} scroll bar, which takes clicks while not drawn; set it to the app's ScrollBar")
    for line in sorted(set(found)):
        print(line)
    return 1 if found else 0

def is_within(o, ancestor):
    while o is not None:
        if o is ancestor:
            return True
        o = o.parent
    return False

if __name__ == "__main__":
    sys.exit(main())
