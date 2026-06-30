#!/usr/bin/env sh
set -eu

PLUGIN_JSON="${1:-plugin.json}"
ARTIFACTS_JSON="${2:-dist/artifacts.json}"

python3 - "$PLUGIN_JSON" "$ARTIFACTS_JSON" <<'PY'
import json
import os
import sys
import tarfile
import zipfile
from urllib.parse import urlparse

plugin_path, artifacts_path = sys.argv[1], sys.argv[2]

with open(plugin_path, "r", encoding="utf-8") as f:
    plugin = json.load(f)

if not os.path.exists(artifacts_path):
    raise SystemExit(f"missing artifacts file: {artifacts_path}")

with open(artifacts_path, "r", encoding="utf-8") as f:
    artifacts = json.load(f)

want = sorted(os.path.basename(urlparse(d["url"]).path) for d in plugin.get("downloads", []))
if not want:
    raise SystemExit("plugin.json has no downloads to verify")

produced = {}
for artifact in artifacts:
    if str(artifact.get("type", "")).lower() != "archive":
        continue
    path = artifact.get("path", "")
    if path:
        produced[os.path.basename(path)] = artifact

missing = [name for name in want if name not in produced]
if missing:
    available = ", ".join(sorted(produced))
    raise SystemExit(f"missing release archives for plugin downloads: {missing}; available: {available}")

for name in want:
    path = produced[name].get("path", "")
    if not path or not os.path.exists(path):
        raise SystemExit(f"archive file does not exist for {name}: {path}")
    if name.endswith(".tar.gz"):
        with tarfile.open(path, "r:gz") as archive:
            members = [os.path.basename(member.name) for member in archive.getmembers()]
    elif name.endswith(".zip"):
        with zipfile.ZipFile(path) as archive:
            members = [os.path.basename(member) for member in archive.namelist()]
    else:
        raise SystemExit(f"unsupported archive extension for {name}")
    if "plugin.json" not in members:
        raise SystemExit(f"{name} does not contain plugin.json")

print("verified release archives: " + ", ".join(want))
PY
