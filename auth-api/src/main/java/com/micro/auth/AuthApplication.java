package com.micro.auth;

import io.swagger.v3.oas.annotations.OpenAPIDefinition;
import io.swagger.v3.oas.annotations.info.Info;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

// Punto de inicio de la Auth API
@SpringBootApplication
// Swagger: título que aparece en la interfaz /docs
@OpenAPIDefinition(info = @Info(title = "Auth API", version = "1.0.0",
        description = "Autenticación y login (Java + SQLite)"))
public class AuthApplication {
    public static void main(String[] args) {
        SpringApplication.run(AuthApplication.class, args);
    }
}
