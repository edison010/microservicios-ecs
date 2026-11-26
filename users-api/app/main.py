# Users API: rutas HTTP para gestionar usuarios.
import sqlite3
from contextlib import asynccontextmanager

# FastAPI: framework usado para crear las rutas del CRUD
from fastapi import Depends, FastAPI, HTTPException, Response, status

from . import repository as repo
from .database import get_db, init_db
from .schemas import UserCreate, UserOut, UserUpdate


# Al iniciar la API se crea la base de datos
@asynccontextmanager
async def lifespan(_: FastAPI):
    init_db()
    yield


app = FastAPI(title="Users API", version="1.0.0", lifespan=lifespan)


def _not_found(user_id: int) -> HTTPException:
    return HTTPException(status.HTTP_404_NOT_FOUND, f"Usuario {user_id} no encontrado")


# Información de la API
@app.get("/")
def root() -> dict:
    return {"service": "users-api", "endpoints": ["/health", "/users", "/users/{id}"], "docs": "/docs"}


# Estado de la API
@app.get("/health")
def health() -> dict:
    return {"status": "ok", "service": "users-api"}


# CRUD - READ: listar usuarios (FastAPI @app.get)
@app.get("/users", response_model=list[UserOut])
def list_users(db: sqlite3.Connection = Depends(get_db)):
    return repo.list_users(db)


# CRUD - READ: buscar usuario por ID (FastAPI @app.get)
@app.get("/users/{user_id}", response_model=UserOut)
def get_user(user_id: int, db: sqlite3.Connection = Depends(get_db)):
    user = repo.get_user(db, user_id)
    if user is None:
        raise _not_found(user_id)
    return user


# CRUD - CREATE: registrar usuario (FastAPI @app.post)
@app.post("/users", response_model=UserOut, status_code=status.HTTP_201_CREATED)
def create_user(data: UserCreate, db: sqlite3.Connection = Depends(get_db)):
    try:
        return repo.create_user(db, data)
    except sqlite3.IntegrityError:
        raise HTTPException(status.HTTP_409_CONFLICT, "El email ya está registrado")


# CRUD - UPDATE: actualizar usuario (FastAPI @app.put)
@app.put("/users/{user_id}", response_model=UserOut)
def update_user(user_id: int, data: UserUpdate, db: sqlite3.Connection = Depends(get_db)):
    try:
        user = repo.update_user(db, user_id, data)
    except sqlite3.IntegrityError:
        raise HTTPException(status.HTTP_409_CONFLICT, "El email ya está registrado")
    if user is None:
        raise _not_found(user_id)
    return user


# CRUD - DELETE: eliminar usuario (FastAPI @app.delete)
@app.delete("/users/{user_id}", status_code=status.HTTP_204_NO_CONTENT)
def delete_user(user_id: int, db: sqlite3.Connection = Depends(get_db)):
    if not repo.delete_user(db, user_id):
        raise _not_found(user_id)
    return Response(status_code=status.HTTP_204_NO_CONTENT)
