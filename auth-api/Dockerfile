# --- Etapa 1: compilar el proyecto con Maven ---
FROM maven:3.9-eclipse-temurin-21 AS build
WORKDIR /src
COPY pom.xml .
RUN mvn -q -B dependency:go-offline
COPY src ./src
RUN mvn -q -B package -DskipTests

# --- Etapa 2: imagen final, solo con Java para ejecutar ---
FROM eclipse-temurin:21-jre
# Base de datos: DB_BACKEND=sqlite usa DB_PATH; DB_BACKEND=dynamodb usa DYNAMODB_TABLE y AWS_REGION
ENV DB_BACKEND=sqlite
ENV DB_PATH=/data/auth.db
# La JVM usa como máximo el 75 % de la memoria del contenedor
ENV JAVA_TOOL_OPTIONS="-XX:MaxRAMPercentage=75"
WORKDIR /app
COPY --from=build /src/target/auth-api.jar app.jar

# Carpeta /data para la base SQLite (volumen). Se usa un usuario sin permisos de root.
RUN useradd --system --uid 10001 appuser && mkdir /data && chown appuser /data
USER appuser
VOLUME ["/data"]

EXPOSE 8001
ENTRYPOINT ["java", "-jar", "app.jar"]
