package com.micro.auth;

import java.util.List;
import java.util.Map;
import java.util.Optional;
import org.springframework.jdbc.core.JdbcTemplate; // Spring JDBC: ejecuta SQL en SQLite
import org.springframework.stereotype.Repository;

// Consultas SQL de auth.db. Los "?" evitan inyección SQL.
@Repository
public class AuthRepository {
    private final JdbcTemplate jdbc;

    public AuthRepository(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    // CREATE (SQL INSERT): guardar usuario nuevo
    public void saveCredentials(String username, String passwordHash) {
        jdbc.update("INSERT INTO credentials (username, password_hash) VALUES (?, ?)", username, passwordHash);
    }

    // READ (SQL SELECT): buscar el hash de un usuario
    public Optional<String> findPasswordHash(String username) {
        return jdbc.queryForList("SELECT password_hash FROM credentials WHERE username = ?", String.class, username)
                .stream().findFirst();
    }

    // CREATE (SQL INSERT): registrar un intento de login
    public void logAttempt(String username, boolean success) {
        jdbc.update("INSERT INTO login_attempts (username, success) VALUES (?, ?)", username, success ? 1 : 0);
    }

    // READ (SQL SELECT): últimos 50 intentos de login
    public List<Map<String, Object>> recentAttempts() {
        return jdbc.queryForList(
                "SELECT id, username, success, created_at FROM login_attempts ORDER BY id DESC LIMIT 50");
    }
}
