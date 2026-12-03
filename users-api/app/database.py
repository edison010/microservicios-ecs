# Conexión y creación de la base de datos (SQLite en local o DynamoDB en AWS).
import os
import sqlite3  # sqlite3: módulo de Python para usar la base SQLite
from collections.abc import Iterator

# Backend elegido solo por variables de entorno: "sqlite" (por defecto) o "dynamodb"
DB_BACKEND = os.getenv("DB_BACKEND", "sqlite").strip().lower()
if DB_BACKEND not in ("sqlite", "dynamodb"):
    raise RuntimeError(f"DB_BACKEND no válido: {DB_BACKEND!r} (usa 'sqlite' o 'dynamodb')")

DB_PATH = os.getenv("DB_PATH", "users.db")

# Tabla de usuarios
SCHEMA = """
CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    name          TEXT    NOT NULL,
    email         TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    created_at    TEXT    NOT NULL DEFAULT (datetime('now')),
    updated_at    TEXT    NOT NULL DEFAULT (datetime('now'))
);
"""


def connect() -> sqlite3.Connection:
    # check_same_thread=False: FastAPI puede usar la conexión desde otro hilo.
    conn = sqlite3.connect(DB_PATH, check_same_thread=False)
    conn.row_factory = sqlite3.Row
    return conn


# Crea la carpeta y la tabla si no existen (en DynamoDB delega en dynamodb.py)
def init_db() -> None:
    if DB_BACKEND == "dynamodb":
        from . import dynamodb

        dynamodb.init_table()
        return
    os.makedirs(os.path.dirname(DB_PATH) or ".", exist_ok=True)
    with connect() as conn:
        conn.execute("PRAGMA journal_mode=WAL")
        conn.executescript(SCHEMA)


# Abre una conexión por petición y la cierra al terminar.
# En DynamoDB entrega la tabla (el cliente boto3 se reutiliza entre peticiones).
def get_db() -> Iterator:
    if DB_BACKEND == "dynamodb":
        from . import dynamodb

        yield dynamodb.get_table()
        return
    conn = connect()
    try:
        yield conn
    finally:
        conn.close()
