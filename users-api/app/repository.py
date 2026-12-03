# Repositorio de usuarios: elige la implementación según DB_BACKEND (sqlite o dynamodb).
# main.py solo usa estas funciones; no sabe qué base de datos hay detrás.
from .database import DB_BACKEND
from .errors import EmailAlreadyRegistered  # noqa: F401 (main.py lo usa como repo.EmailAlreadyRegistered)
from .schemas import UserCreate, UserUpdate

if DB_BACKEND == "dynamodb":
    from . import repository_dynamodb as _impl
else:
    from . import repository_sqlite as _impl


# READ: todos los usuarios (ordenados por id, sin password_hash)
def list_users(db) -> list[dict]:
    return _impl.list_users(db)


# READ: un usuario por ID
def get_user(db, user_id: int) -> dict | None:
    return _impl.get_user(db, user_id)


# CREATE: nuevo usuario (lanza EmailAlreadyRegistered si el email existe)
def create_user(db, data: UserCreate) -> dict:
    return _impl.create_user(db, data)


# UPDATE: modificar usuario (None si no existe)
def update_user(db, user_id: int, data: UserUpdate) -> dict | None:
    return _impl.update_user(db, user_id, data)


# DELETE: borrar usuario (False si no existe)
def delete_user(db, user_id: int) -> bool:
    return _impl.delete_user(db, user_id)
