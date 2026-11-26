package com.micro.auth;

// Swagger: ejemplos que se muestran en la interfaz /docs
import io.swagger.v3.oas.annotations.media.Schema;
// Jakarta Validation: reglas para validar los datos recibidos
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

// Datos que llegan en register y login (con validación)
public record CredentialsRequest(
        @Schema(example = "ana") @NotBlank @Size(max = 100) String username,
        @Schema(example = "secreto123") @NotBlank @Size(min = 6, max = 128) String password) {
}
