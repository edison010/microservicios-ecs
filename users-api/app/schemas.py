# Modelos de entrada y salida (validan los datos automáticamente).
# Pydantic (incluido con FastAPI): valida los datos que llegan en el body
from pydantic import BaseModel, ConfigDict, Field

EMAIL_PATTERN = r"^[^@\s]+@[^@\s]+\.[^@\s]+$"


# Datos para crear un usuario
class UserCreate(BaseModel):
    model_config = ConfigDict(str_strip_whitespace=True)
    name: str = Field(min_length=1, max_length=100, examples=["Ana Pérez"])
    email: str = Field(pattern=EMAIL_PATTERN, max_length=255, examples=["ana@mail.com"])
    password: str = Field(min_length=6, max_length=128, examples=["secreto123"])


# Datos para actualizar (todos opcionales)
class UserUpdate(BaseModel):
    model_config = ConfigDict(str_strip_whitespace=True)
    name: str | None = Field(default=None, min_length=1, max_length=100, examples=["Ana María"])
    email: str | None = Field(default=None, pattern=EMAIL_PATTERN, max_length=255, examples=["ana.maria@mail.com"])
    password: str | None = Field(default=None, min_length=6, max_length=128, examples=["nuevaClave123"])


# Lo que devuelve la API (sin contraseña)
class UserOut(BaseModel):
    id: int
    name: str
    email: str
    created_at: str
    updated_at: str
