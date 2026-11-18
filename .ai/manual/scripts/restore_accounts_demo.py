"""Restore only the explicitly backed-up documentation runtime after its host stops."""
import hashlib
import json
import socket
import sqlite3
from pathlib import Path

base = Path(__file__).resolve().parents[1] / '.local'
runtime = base / 'runtime'
backup = base / 'accounts-live-test'
with socket.socket() as s:
    if s.connect_ex(('127.0.0.1', 18345)) == 0:
        raise SystemExit('Stop the isolated API before restoring its database')
dbpath = runtime / 'db/manual.db'
assert dbpath.resolve().is_relative_to(runtime.resolve())
source = sqlite3.connect((backup / 'before.db').as_uri() + '?mode=ro', uri=True)
destination = sqlite3.connect(dbpath)
source.backup(destination)
assert destination.execute('pragma integrity_check').fetchone()[0] == 'ok'
expected = json.loads((backup / 'baseline.json').read_text(encoding='utf-8'))
for table, count in expected['counts'].items():
    assert destination.execute('select count(*) from "' + table + '"').fetchone()[0] == count, table
destination.close()
source.close()
(runtime / 'config.yaml').write_bytes((backup / 'before-config.yaml').read_bytes())
assert hashlib.sha256((runtime / 'config.yaml').read_bytes()).hexdigest() == expected['configHash']
print('Restored documentation database and configuration; integrity and all baseline table counts verified.')
