"""Publish a small read-only summary of Duplicati's last recorded run."""

import sqlite3
import sys
from contextlib import closing
from datetime import datetime
from pathlib import Path

database, output = map(Path, sys.argv[1:])
try:
    with closing(sqlite3.connect(database.as_uri() + "?mode=ro", uri=True)) as db:
        row = db.execute(
            """SELECT Name, Value FROM Metadata
               WHERE Name IN ('LastBackupFinished', 'LastErrorDate') AND Value <> ''
               ORDER BY Value DESC, Name DESC LIMIT 1"""
        ).fetchone()
    summary = "Nessun backup registrato"
    if row:
        event, timestamp = row
        when = datetime.fromisoformat(timestamp).astimezone()
        label = "Ultimo errore" if event == "LastErrorDate" else "Backup completato"
        summary = f"{label} · {when:%d/%m %H:%M}"
except (sqlite3.Error, ValueError):
    summary = "Stato backup non disponibile"

temp = output.with_suffix(".tmp")
temp.write_text(summary)
temp.replace(output)
