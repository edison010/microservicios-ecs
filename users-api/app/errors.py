# Errores del repositorio, comunes a SQLite y DynamoDB.


# El email ya pertenece a otro usuario (la API responde 409)
class EmailAlreadyRegistered(Exception):
    pass
