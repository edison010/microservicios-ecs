# Imagen base con Node.js
FROM node:22-alpine

# DB_BACKEND=sqlite (por defecto, usa DB_PATH) o dynamodb (usa DYNAMODB_TABLE y AWS_REGION; credenciales del rol de la tarea ECS)
ENV NODE_ENV=production \
    DB_BACKEND=sqlite \
    DB_PATH=/data/products.db

WORKDIR /app
# Instalar dependencias
COPY package.json package-lock.json ./
RUN npm ci --omit=dev

# Copiar el código
COPY src ./src
COPY docs ./docs

# Carpeta /data para la base SQLite (volumen). Se usa el usuario "node", sin permisos de root.
RUN mkdir /data && chown node /data
USER node
VOLUME ["/data"]

EXPOSE 8003
CMD ["node", "--disable-warning=ExperimentalWarning", "src/server.js"]
