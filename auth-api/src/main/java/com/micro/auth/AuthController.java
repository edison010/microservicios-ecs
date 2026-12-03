package com.micro.auth;

import jakarta.validation.Valid;
import java.util.List;
import java.util.Map;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
// Spring Boot Web: anotaciones para crear las rutas HTTP
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

// Rutas HTTP de autenticación, todas bajo /auth
@RestController
@RequestMapping("/auth")
public class AuthController {
    private final AuthRepository repository;
    private final PasswordHasher hasher;

    public AuthController(AuthRepository repository, PasswordHasher hasher) {
        this.repository = repository;
        this.hasher = hasher;
    }

    // Estado de la API
    @GetMapping("/health")
    public Map<String, String> health() {
        return Map.of("status", "ok", "service", "auth-api");
    }

    // CREATE: registrar credenciales (Spring @PostMapping)
    @PostMapping("/register")
    public ResponseEntity<Map<String, Object>> register(@Valid @RequestBody CredentialsRequest req) {
        // Si el usuario ya existe, responder 409
        if (repository.findPasswordHash(req.username()).isPresent()) {
            return ResponseEntity.status(HttpStatus.CONFLICT).body(Map.of("error", "El usuario ya existe"));
        }
        // Si otro registro igual llegó al mismo tiempo, la base lo rechaza: también 409
        if (!repository.saveCredentials(req.username(), hasher.hash(req.password()))) {
            return ResponseEntity.status(HttpStatus.CONFLICT).body(Map.of("error", "El usuario ya existe"));
        }
        return ResponseEntity.status(HttpStatus.CREATED)
                .body(Map.of("username", req.username(), "message", "Credenciales registradas"));
    }

    // Login: valida credenciales y responde si son válidas o no (Spring @PostMapping)
    @PostMapping("/login")
    public ResponseEntity<Map<String, Object>> login(@Valid @RequestBody CredentialsRequest req) {
        boolean valid = repository.findPasswordHash(req.username())
                .map(hash -> hasher.matches(req.password(), hash))
                .orElse(false);
        repository.logAttempt(req.username(), valid);
        return ResponseEntity.status(valid ? HttpStatus.OK : HttpStatus.UNAUTHORIZED).body(Map.of(
                "valid", valid,
                "message", valid ? "Credenciales válidas" : "Credenciales inválidas"));
    }

    // READ: historial de intentos de login (Spring @GetMapping)
    @GetMapping("/logins")
    public List<Map<String, Object>> logins() {
        return repository.recentAttempts();
    }
}
