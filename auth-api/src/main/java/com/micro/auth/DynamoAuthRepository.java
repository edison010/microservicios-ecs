package com.micro.auth;

import java.net.URI;
import java.time.LocalDateTime;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.stereotype.Repository;
// AWS SDK v2: cliente de DynamoDB
import software.amazon.awssdk.auth.credentials.DefaultCredentialsProvider;
import software.amazon.awssdk.http.urlconnection.UrlConnectionHttpClient;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.dynamodb.DynamoDbClient;
import software.amazon.awssdk.services.dynamodb.DynamoDbClientBuilder;
import software.amazon.awssdk.services.dynamodb.model.AttributeDefinition;
import software.amazon.awssdk.services.dynamodb.model.AttributeValue;
import software.amazon.awssdk.services.dynamodb.model.BillingMode;
import software.amazon.awssdk.services.dynamodb.model.ConditionalCheckFailedException;
import software.amazon.awssdk.services.dynamodb.model.KeySchemaElement;
import software.amazon.awssdk.services.dynamodb.model.KeyType;
import software.amazon.awssdk.services.dynamodb.model.ResourceInUseException;
import software.amazon.awssdk.services.dynamodb.model.ReturnValue;
import software.amazon.awssdk.services.dynamodb.model.ScalarAttributeType;

// Datos de auth en una sola tabla DynamoDB (clave de partición "pk", sin clave de ordenación):
//   pk = "USER#<username>" -> password_hash, created_at
//   pk = "ATTEMPT#<n>"     -> id, username, success (0/1), created_at
//   pk = "COUNTER"         -> seq (contador atómico para el id de los intentos)
// Se activa con DB_BACKEND=dynamodb. Las credenciales salen de la cadena por defecto
// del SDK (rol de la tarea ECS en AWS); nunca se escriben claves en el código.
@Repository
@ConditionalOnProperty(name = "app.db-backend", havingValue = "dynamodb")
public class DynamoAuthRepository implements AuthRepository {
    // Mismo formato que datetime('now') de SQLite (hora UTC)
    private static final DateTimeFormatter TS = DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss");
    private static final String USER = "USER#";
    private static final String ATTEMPT = "ATTEMPT#";
    private static final String COUNTER = "COUNTER";

    private final DynamoDbClient dynamo;
    private final String table;

    public DynamoAuthRepository(@Value("${app.dynamodb.table}") String table,
                                @Value("${app.dynamodb.region}") String region,
                                @Value("${app.dynamodb.endpoint:}") String endpoint) {
        this.table = table;
        DynamoDbClientBuilder builder = DynamoDbClient.builder()
                .region(Region.of(region))
                .credentialsProvider(DefaultCredentialsProvider.create())
                .httpClientBuilder(UrlConnectionHttpClient.builder());
        // DYNAMODB_ENDPOINT solo para pruebas locales (moto / DynamoDB Local)
        boolean local = endpoint != null && !endpoint.isBlank();
        if (local) {
            builder.endpointOverride(URI.create(endpoint));
        }
        this.dynamo = builder.build();
        if (local) {
            createTableIfMissing();
        }
    }

    // En AWS la tabla ya existe; aquí solo se crea para pruebas locales
    private void createTableIfMissing() {
        try {
            dynamo.createTable(r -> r.tableName(table)
                    .attributeDefinitions(AttributeDefinition.builder()
                            .attributeName("pk").attributeType(ScalarAttributeType.S).build())
                    .keySchema(KeySchemaElement.builder().attributeName("pk").keyType(KeyType.HASH).build())
                    .billingMode(BillingMode.PAY_PER_REQUEST));
        } catch (ResourceInUseException e) {
            // La tabla ya existía
        }
    }

    private static AttributeValue s(String value) {
        return AttributeValue.builder().s(value).build();
    }

    private static AttributeValue n(long value) {
        return AttributeValue.builder().n(Long.toString(value)).build();
    }

    private static String now() {
        return LocalDateTime.now(ZoneOffset.UTC).format(TS);
    }

    // CREATE (PutItem condicional): guardar usuario nuevo.
    // attribute_not_exists(pk) hace el papel de la restricción UNIQUE de SQLite.
    @Override
    public boolean saveCredentials(String username, String passwordHash) {
        try {
            dynamo.putItem(r -> r.tableName(table)
                    .item(Map.of("pk", s(USER + username),
                            "password_hash", s(passwordHash),
                            "created_at", s(now())))
                    .conditionExpression("attribute_not_exists(pk)"));
            return true;
        } catch (ConditionalCheckFailedException e) {
            return false;
        }
    }

    // READ (GetItem): buscar el hash de un usuario
    @Override
    public Optional<String> findPasswordHash(String username) {
        var item = dynamo.getItem(r -> r.tableName(table)
                .key(Map.of("pk", s(USER + username)))
                .consistentRead(true)).item();
        if (item == null || !item.containsKey("password_hash")) {
            return Optional.empty();
        }
        return Optional.of(item.get("password_hash").s());
    }

    // CREATE (UpdateItem ADD + PutItem): registrar un intento de login con id incremental
    @Override
    public void logAttempt(String username, boolean success) {
        long id = Long.parseLong(dynamo.updateItem(r -> r.tableName(table)
                .key(Map.of("pk", s(COUNTER)))
                .updateExpression("ADD seq :one")
                .expressionAttributeValues(Map.of(":one", n(1)))
                .returnValues(ReturnValue.UPDATED_NEW)).attributes().get("seq").n());
        dynamo.putItem(r -> r.tableName(table)
                .item(Map.of("pk", s(ATTEMPT + id),
                        "id", n(id),
                        "username", s(username),
                        "success", n(success ? 1 : 0),
                        "created_at", s(now()))));
    }

    // READ (Scan): últimos 50 intentos de login, del más nuevo al más viejo
    @Override
    public List<Map<String, Object>> recentAttempts() {
        List<Map<String, Object>> rows = new ArrayList<>();
        dynamo.scanPaginator(r -> r.tableName(table)
                        .filterExpression("begins_with(pk, :p)")
                        .expressionAttributeValues(Map.of(":p", s(ATTEMPT))))
                .items().forEach(item -> {
                    Map<String, Object> row = new LinkedHashMap<>();
                    row.put("id", Long.parseLong(item.get("id").n()));
                    row.put("username", item.get("username").s());
                    row.put("success", Integer.parseInt(item.get("success").n()));
                    row.put("created_at", item.get("created_at").s());
                    rows.add(row);
                });
        rows.sort(Comparator.comparingLong((Map<String, Object> m) -> (Long) m.get("id")).reversed());
        return rows.size() > 50 ? new ArrayList<>(rows.subList(0, 50)) : rows;
    }
}
