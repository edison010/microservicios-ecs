package com.micro.auth;

import java.util.List;
import java.util.Map;
import java.util.Optional;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.jdbc.core.JdbcTemplate; // Spring JDBC: ejecuta SQL en SQLite
import org.springframework.stereotype.Repository;

// Consultas SQL de auth.db. Los "?" evitan inyección SQL.
// Se activa con DB_BACKEND=sqlite (o si la variable no existe).
@Repository
@ConditionalOnProperty(name = "app.db-backend", havingValue = "sqlite", matchIfMissing = true)
public class SqliteAuthRepository implements AuthRepository {
    private final JdbcTemplate jdbc;

    public SqliteAuthRepository(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    // CREATE (SQL INSERT): guardar usuario nuevo
    @Override
    public boolean saveCredentials(String username, String passwordHash) {
        // OR IGNORE: si la restricción UNIQUE de username lo rechaza, no inserta nada (0 filas)
        return jdbc.update("INSERT OR IGNORE INTO credentials (username, password_hash) VALUES (?, ?)",
                username, passwordHash) == 1;
    }

    // READ (SQL SELECT): buscar el hash de un usuario
    @Override
    public Optional<String> findPasswordHash(String username) {
        return jdbc.queryForList("SELECT password_hash FROM credentials WHERE username = ?", String.class, username)
                .stream().findFirst();
    }

    // CREATE (SQL INSERT): registrar un intento de login
    @Override
    public void logAttempt(String username, boolean success) {
        jdbc.update("INSERT INTO login_attempts (username, success) VALUES (?, ?)", username, success ? 1 : 0);
    }

    // READ (SQL SELECT): últimos 50 intentos de login
    @Override
    public List<Map<String, Object>> recentAttempts() {
        return jdbc.queryForList(
                "SELECT id, username, success, created_at FROM login_attempts ORDER BY id DESC LIMIT 50");
    }
}
