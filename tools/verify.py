"""Check the gameplay inputs without starting Civ V or running a game DLL."""
from pathlib import Path
from zipfile import ZipFile
from hashlib import sha256
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[1]
MODS = ROOT / "studio" / "Mods"


def collect():
    files = {}
    for item in sorted(MODS.rglob("*")):
        if not item.is_file():
            continue
        if item.suffix.lower() == ".zip":
            with ZipFile(item) as z:
                for entry in z.infolist():
                    if not entry.is_dir():
                        add(files, entry.filename, z.read(entry))
        else:
            add(files, item.relative_to(MODS).as_posix(), item.read_bytes())
    return files


def add(files, key, data):
    key = key.replace("\\", "/").lower()
    if key.startswith("/") or ".." in key.split("/") or key in files:
        raise ValueError("Invalid or repeated path " + key)
    files[key] = data


def verify():
    files = collect()
    mods = set()
    for name, data in files.items():
        if not name.endswith(".modinfo"):
            continue
        root = ET.fromstring(data)
        uid = root.attrib["id"].lower()
        if uid in mods:
            raise ValueError("Repeated mod " + uid)
        mods.add(uid)
        for entry in root.findall("Files/File"):
            key = name.rsplit("/", 1)[0] + "/" + entry.text.strip().replace("\\", "/").lower()
            if key not in files:
                raise ValueError("Missing " + key)
        print(root.findtext("Properties/Name"), root.attrib["version"])
    if len(mods) != 13:
        raise ValueError("Expected 13 inputs")
    dlls = [sha256(b).hexdigest() for k, b in files.items() if k.endswith(".dll")]
    if dlls != ["90d679e5f6ee05b19fe55123745f27f950e4ca4e9ebf74903bfb141bdb830060"]:
        raise ValueError("Expected the single v92 game core")
    inventory = "".join(sha256(b).hexdigest() + "  " + k + "\n" for k, b in sorted(files.items()))
    if inventory != (ROOT / "docs" / "gameplay.sha256").read_text(encoding="utf-8"):
        raise ValueError("Gameplay input differs from docs/gameplay.sha256")
    print(f"Verified {len(files)} files in 13 mods with one game core")


if __name__ == "__main__":
    verify()
