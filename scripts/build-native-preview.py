"""Build a signed variant of the app with its own bundle identity.

Defaults build the isolated preview: the `preview` tag keeps its data apart.
Pass other values for a daily-driver build that shares the real data directory.
"""

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import tempfile
import os


parser = argparse.ArgumentParser()
parser.add_argument("--name", default="Linekey Preview")
parser.add_argument("--slug", default="linekey-preview")
parser.add_argument("--identifier", default="local.caret.desktop.preview")
parser.add_argument("--signing-identity", help="override the macOS signing identity")
parser.add_argument("--tags", default="preview")
parser.add_argument("--out", default="build/native-preview")
args = parser.parse_args()

root = Path(__file__).resolve().parents[1]
out = root / args.out

with tempfile.TemporaryDirectory(prefix="caret-preview-") as work:
    stage = Path(work)
    for source in [*root.glob("*.go"), root / "go.mod", root / "go.sum"]:
        shutil.copy2(source, stage)
    shutil.copytree(root / "templates" / "markdown", stage / "templates" / "markdown")
    (stage / "locales").mkdir()
    shutil.copy2(root / "locales" / "native.json", stage / "locales")
    (stage / "assets" / "img").mkdir(parents=True)
    for image in ["caret.png", "caret-tray.png"]:
        shutil.copy2(root / "assets" / "img" / image, stage / "assets" / "img")

    config = json.loads((root / "mygo.json").read_text())
    config.update(name=args.name, slug=args.slug, identifier=args.identifier)
    if args.signing_identity:
        config.setdefault("macos", {})["signingIdentity"] = args.signing_identity
    (stage / "mygo.json").write_text(json.dumps(config, indent=2))
    env = {**os.environ}
    if args.tags:
        env["GOFLAGS"] = f"-tags={args.tags}"
    subprocess.run(
        ["go", "tool", "mygo", "build", "-skip-dmg", "-o", str(out)],
        check=True,
        cwd=stage,
        env=env,
    )
