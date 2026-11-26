package com.micro.auth;

import java.util.List;
import java.util.Map;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

// Información de la API en la ruta "/"
@RestController
public class RootController {
    @GetMapping("/")
    public Map<String, Object> root() {
        return Map.of("service", "auth-api", "docs", "/docs",
                "endpoints", List.of("/auth/health", "/auth/register", "/auth/login", "/auth/logins"));
    }
}
