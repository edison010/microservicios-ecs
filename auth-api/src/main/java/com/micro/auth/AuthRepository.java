package com.micro.auth;

import java.util.List;
import java.util.Map;
import java.util.Optional;

// Acceso a datos de auth. Hay dos implementaciones y se elige con la variable DB_BACKEND:
//   sqlite   -> SqliteAuthRepository (por defecto, archivo DB_PATH)
//   dynamodb -> DynamoAuthRepository (tabla DYNAMODB_TABLE en AWS)
public interface AuthRepository {

    // CREATE: guardar usuario nuevo. Devuelve false si el usuario ya existía.
    boolean saveCredentials(String username, String passwordHash);

    // READ: buscar el hash de un usuario
    Optional<String> findPasswordHash(String username);

    // CREATE: registrar un intento de login
    void logAttempt(String username, boolean success);

    // READ: últimos 50 intentos de login (claves: id, username, success, created_at)
    List<Map<String, Object>> recentAttempts();
}
