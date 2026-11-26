package com.micro.auth;

import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.util.HexFormat;
import javax.crypto.SecretKeyFactory;
import javax.crypto.spec.PBEKeySpec;
import org.springframework.stereotype.Component;

// Hash de contraseñas con PBKDF2-SHA256. Se guarda como "salt$hash".
@Component
public class PasswordHasher {
    private static final int ITERATIONS = 200_000;
    private static final HexFormat HEX = HexFormat.of();
    private final SecureRandom random = new SecureRandom();

    // Crea el hash de una contraseña nueva
    public String hash(String password) {
        byte[] salt = new byte[16];
        random.nextBytes(salt);
        return HEX.formatHex(salt) + "$" + HEX.formatHex(derive(password, salt));
    }

    // Verifica si la contraseña coincide con el hash guardado
    public boolean matches(String password, String stored) {
        String[] parts = stored.split("\\$");
        byte[] expected = HEX.parseHex(parts[1]);
        return MessageDigest.isEqual(expected, derive(password, HEX.parseHex(parts[0])));
    }

    private byte[] derive(String password, byte[] salt) {
        try {
            var spec = new PBEKeySpec(password.toCharArray(), salt, ITERATIONS, 256);
            return SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).getEncoded();
        } catch (GeneralSecurityException e) {
            throw new IllegalStateException(e);
        }
    }
}
