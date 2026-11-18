"""Snapshot/restore documentation data only; never touches development data."""
import hashlib
import json
import socket
import sqlite3
import sys
from pathlib import Path

base = Path(__file__).resolve().parents[1] / '.local'
runtime = base / 'runtime'
backup = base / 'accounts-audit-20261118'
for port in (18345, 18346):
    with socket.socket() as s:
        if s.connect_ex(('127.0.0.1', port)) == 0:
            raise SystemExit(f'Stop isolated service {port} first')
dbpath = runtime / 'db/manual.db'
assert dbpath.resolve().is_relative_to(runtime.resolve())
def digest(db):
    return hashlib.sha256('\n'.join(db.iterdump()).encode()).hexdigest()
if sys.argv[1] == 'backup':
    backup.mkdir(exist_ok=False)
    with sqlite3.connect(dbpath.as_uri() + '?mode=ro', uri=True) as src, sqlite3.connect(backup / 'before.db') as dst:
        src.backup(dst)
        state = {'dumpHash': digest(dst)}
    raw = (runtime / 'config.yaml').read_bytes()
    (backup / 'config.yaml').write_bytes(raw)
    state['configHash'] = hashlib.sha256(raw).hexdigest()
    (backup / 'baseline.json').write_text(json.dumps(state), encoding='utf-8')
    print('Documentation SQLite and config snapshot saved')
elif sys.argv[1] == 'restore':
    state = json.loads((backup / 'baseline.json').read_text())
    with sqlite3.connect((backup / 'before.db').as_uri() + '?mode=ro', uri=True) as src, sqlite3.connect(dbpath) as dst:
        src.backup(dst)
        assert dst.execute('pragma integrity_check').fetchone()[0] == 'ok'
        assert digest(dst) == state['dumpHash']
    raw = (backup / 'config.yaml').read_bytes()
    assert hashlib.sha256(raw).hexdigest() == state['configHash']
    (runtime / 'config.yaml').write_bytes(raw)
    print('Restored: complete SQLite logical dump and configuration hashes match baseline')
else:
    raise SystemExit('Expected backup or restore')
