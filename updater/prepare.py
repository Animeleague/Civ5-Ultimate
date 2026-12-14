"""Reproduce the original data archive without running the player build."""
from hashlib import sha256
from io import BytesIO
from pathlib import Path
import re
import sys
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parent
DEST = ROOT / 'src' / 'content.zip'


def prepare(source):
    content = {}
    with ZipFile(source) as archive:
        for item in archive.infolist():
            name = item.filename.removeprefix('MP_MODSPACK/')
            if item.is_dir() or not name.startswith(('Mods/', 'Override/')):
                continue
            if name in content or '..' in name.split('/') or '\\' in name:
                raise ValueError('Unexpected archive entry')
            content[name] = archive.read(item)
    if len(content) != 881:
        raise ValueError('Expected 881 Trade Fix 1 data files')
    entries = sorted(content.items())
    checks = ''.join(sha256(b).hexdigest() + '  ' + p + '\r\n' for p, b in entries)
    stream = BytesIO()
    with ZipFile(stream, 'w') as out:
        for path, data in [('Read me first.txt', (ROOT / 'Manual-Update.txt').read_bytes()),
                           ('SHA256SUMS.txt', checks.encode()), *entries]:
            entry = ZipInfo(path, (2026, 12, 13, 20, 51, 2))
            entry.create_system = 3
            entry.external_attr = 0o600 << 16
            out.writestr(entry, data, compress_type=ZIP_DEFLATED, compresslevel=7)
    expected = re.search(r'archiveHash\s*=\s*"([0-9a-f]{64})"',
                         (ROOT / 'src' / 'versions.go').read_text()).group(1)
    payload = stream.getvalue()
    if sha256(payload).hexdigest() != expected:
        raise ValueError('Archive differs from the original Trade Fix 1 data')
    if DEST.exists() and DEST.read_bytes() != payload:
        raise FileExistsError('Move the existing content.zip before continuing')
    if not DEST.exists():
        with DEST.open('xb') as output:
            output.write(payload)
    print('Verified', expected, DEST)


if __name__ == '__main__':
    if len(sys.argv) != 2:
        sys.exit('Usage: python3 updater/prepare.py PATH_TO_LOCAL_TRADE_FIX_1_ARCHIVE')
    prepare(sys.argv[1])
