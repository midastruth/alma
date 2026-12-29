#!/usr/bin/env python3
"""Writes this fork's app name where the mobile apps show "Alma".

The desktop app and the Web UI get theirs when they run (desktop-native's
i18n/brand.go). The mobile ones read files, so run this again after a sync:

    python3 scripts/omalchemy/name.py

Only what is shown changes: a translation's value, never its key (the
English in the source), and never an id, a path or a target's name.
"""
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
NAME = "omalchemy"
WORD = re.compile(r"\bAlma\b(?! Computer Use)", re.A)
RULES = [
    # "key" = "value";
    (["ios-native/Alma/Resources/*.lproj/*.strings", "ios-native/AlmaWidgets/*.lproj/*.strings", "android-native/app/src/main/assets/l10n/*.strings"],
     re.compile(r'(?<=" = ")(?:[^"\\]|\\.)*(?=";)')),
    (["android-native/app/src/main/res/values*/strings.xml"], re.compile(r"(?<=>)[^<>]+(?=</string>)")),
    (["android-native/app/src/main/AndroidManifest.xml"], re.compile(r'(?<=android:label=")[^"]*')),
    (["ios-native/project.yml"], re.compile(r"(?<=CFBundleDisplayName: ).*|(?<=UsageDescription: ).*")),
    (["ios-native/Alma/Info.plist", "ios-native/AlmaWidgets/Info.plist"],
     re.compile(r"(?<=<key>CFBundleDisplayName</key>)\s*<string>[^<]*|(?<=UsageDescription</key>)\s*<string>[^<]*")),
]

for globs, where in RULES:
    for path in sorted(p for g in globs for p in ROOT.glob(g)):
        old = path.read_bytes().decode()
        new = where.sub(lambda m: WORD.sub(NAME, m[0]), old)
        if new != old:
            path.write_bytes(new.encode())
            print(path.relative_to(ROOT))
