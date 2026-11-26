# Hash de contraseñas: nunca se guardan en texto plano.
import hashlib
import hmac
import os

ITERATIONS = 200_000


# Genera "salt$hash" con PBKDF2-SHA256
def hash_password(password: str) -> str:
    salt = os.urandom(16)
    digest = hashlib.pbkdf2_hmac("sha256", password.encode(), salt, ITERATIONS)
    return f"{salt.hex()}${digest.hex()}"


# Compara una contraseña con el hash guardado
def verify_password(password: str, stored: str) -> bool:
    salt_hex, digest_hex = stored.split("$")
    digest = hashlib.pbkdf2_hmac("sha256", password.encode(), bytes.fromhex(salt_hex), ITERATIONS)
    return hmac.compare_digest(digest.hex(), digest_hex)
