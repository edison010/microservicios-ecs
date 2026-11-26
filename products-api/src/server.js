import { fileURLToPath } from 'node:url';
import express from 'express'; // Express: framework para crear la API REST en Node.js
import { openDatabase } from './db.js';
import { createProductRepository } from './productRepository.js';
import { productRoutes } from './productRoutes.js';

// Configuración desde variables de entorno
const PORT = Number(process.env.PORT ?? 8003);
const DB_PATH = process.env.DB_PATH ?? './data/products.db';

const db = openDatabase(DB_PATH);
const app = express();

// Leer el body en formato JSON
app.use(express.json({ limit: '1mb' }));
app.get('/', (_req, res) => res.json({ service: 'products-api', docs: '/docs', endpoints: ['/health', '/products', '/products/{id}'] }));
// Swagger: interfaz gráfica en /docs (archivos de la carpeta docs/)
const docsFile = (name) => fileURLToPath(new URL(`../docs/${name}`, import.meta.url));
app.get('/docs', (_req, res) => res.sendFile(docsFile('index.html')));
app.get('/openapi.json', (_req, res) => res.sendFile(docsFile('openapi.json')));
app.get('/health', (_req, res) => res.json({ status: 'ok', service: 'products-api' }));
app.use('/products', productRoutes(createProductRepository(db)));

// Ruta no encontrada
app.use((_req, res) => res.status(404).json({ error: 'Ruta no encontrada' }));
// Manejo de errores: JSON inválido da 400, errores inesperados dan 500
app.use((err, _req, res, _next) => {
  const status = err.status ?? 500;
  if (status >= 500) console.error(err);
  res.status(status).json({ error: status >= 500 ? 'Error interno' : err.message });
});

const server = app.listen(PORT, () => console.log(`products-api listening on :${PORT} (db: ${DB_PATH})`));

// Cerrar la base de datos al detener el contenedor
for (const signal of ['SIGTERM', 'SIGINT']) {
  process.on(signal, () => server.close(() => { db.close(); process.exit(0); }));
}
