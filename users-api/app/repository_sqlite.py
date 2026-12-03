# Implementación SQLite del repositorio: consultas SQL de usuarios. Los "?" evitan inyección SQL.
import sqlite3  # sqlite3: ejecuta las consultas SQL del CRUD

from .errors import EmailAlreadyRegistered

from .schemas import UserCreate, UserUpdate
from .security import hash_password

# Columnas que se devuelven (no incluye password_hash)
PUBLIC_COLUMNS = "id, name, email, created_at, updated_at"


# READ (SQL SELECT): todos los usuarios
def list_users(db: sqlite3.Connection) -> list[dict]:
    return [dict(r) for r in db.execute(f"SELECT {PUBLIC_COLUMNS} FROM users ORDER BY id")]


# READ (SQL SELECT): un usuario por ID
def get_user(db: sqlite3.Connection, user_id: int) -> dict | None:
    row = db.execute(f"SELECT {PUBLIC_COLUMNS} FROM users WHERE id = ?", (user_id,)).fetchone()
    return dict(row) if row else None


# CREATE (SQL INSERT): nuevo usuario
def create_user(db: sqlite3.Connection, data: UserCreate) -> dict:
    try:
        cur = db.execute(
            "INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)",
            (data.name, data.email.lower(), hash_password(data.password)),
        )
    except sqlite3.IntegrityError:
        # El índice UNIQUE de email rechazó el registro
        raise EmailAlreadyRegistered()
    db.commit()
    return get_user(db, cur.lastrowid)


# UPDATE (SQL UPDATE): modificar usuario
def update_user(db: sqlite3.Connection, user_id: int, data: UserUpdate) -> dict | None:
    fields = data.model_dump(exclude_none=True)
    if "email" in fields:
        fields["email"] = fields["email"].lower()
    if "password" in fields:
        fields["password_hash"] = hash_password(fields.pop("password"))
    if fields:
        # Los nombres de columna vienen del modelo, no del usuario: es seguro.
        assignments = ", ".join(f"{col} = ?" for col in fields)
        try:
            db.execute(
                f"UPDATE users SET {assignments}, updated_at = datetime('now') WHERE id = ?",
                (*fields.values(), user_id),
            )
        except sqlite3.IntegrityError:
            raise EmailAlreadyRegistered()
        db.commit()
    return get_user(db, user_id)


# DELETE (SQL DELETE): borrar usuario
def delete_user(db: sqlite3.Connection, user_id: int) -> bool:
    cur = db.execute("DELETE FROM users WHERE id = ?", (user_id,))
    db.commit()
    return cur.rowcount > 0
