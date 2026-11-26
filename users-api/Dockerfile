# Imagen base con Python
FROM python:3.12-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    DB_PATH=/data/users.db

WORKDIR /app
# Instalar dependencias
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copiar el código
COPY app ./app

# Carpeta /data para la base SQLite (volumen). Se usa un usuario sin permisos de root.
RUN useradd --system --uid 10001 appuser && mkdir /data && chown appuser /data
USER appuser
VOLUME ["/data"]

# Puerto y comando para iniciar la API
EXPOSE 8000
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
