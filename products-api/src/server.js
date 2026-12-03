import { fileURLToPath } from 'node:url';
import express from 'express'; // Express: framework para crear la API REST en Node.js
import { productRoutes } from './productRoutes.js';

// Configuración desde variables de entorno
const PORT = Number(process.env.PORT ?? 8003);
const DB_BACKEND = (process.env.DB_BACKEND ?? 'sqlite').toLowerCase(); // 'sqlite' (por defecto) o 'dynamodb'
const DB_PATH = process.env.DB_PATH ?? './data/products.db';

// Elige el repositorio según DB_BACKEND. Import dinámico: en modo dynamodb no se abre SQLite.
async function createRepository() {
  if (DB_BACKEND === 'dynamodb') {
    const { createDynamoProductRepository } = await import('./dynamoProductRepository.js');
    const repo = await createDynamoProductRepository();
    return { repo, label: `dynamodb:${process.env.DYNAMODB_TABLE ?? 'products_table'}` };
  }
  if (DB_BACKEND !== 'sqlite') throw new Error(`DB_BACKEND no soportado: ${DB_BACKEND} (usa sqlite o dynamodb)`);
  const { openDatabase } = await import('./db.js');
  const { createProductRepository } = await import('./productRepository.js');
  return { repo: createProductRepository(openDatabase(DB_PATH)), label: DB_PATH };
}

const { repo, label } = await createRepository();
const app = express();

// Leer el body en formato JSON
app.use(express.json({ limit: '1mb' }));
app.get('/', (_req, res) => res.json({ service: 'products-api', docs: '/docs', endpoints: ['/health', '/products', '/products/{id}'] }));
// Swagger: interfaz gráfica en /docs (archivos de la carpeta docs/)
const docsFile = (name) => fileURLToPath(new URL(`../docs/${name}`, import.meta.url));
app.get('/docs', (_req, res) => res.sendFile(docsFile('index.html')));
app.get('/openapi.json', (_req, res) => res.sendFile(docsFile('openapi.json')));
app.get('/health', (_req, res) => res.json({ status: 'ok', service: 'products-api' }));
app.use('/products', productRoutes(repo));

// Ruta no encontrada
app.use((_req, res) => res.status(404).json({ error: 'Ruta no encontrada' }));
// Manejo de errores: JSON inválido da 400, errores inesperados dan 500
app.use((err, _req, res, _next) => {
  const status = err.status ?? 500;
  if (status >= 500) console.error(err);
  res.status(status).json({ error: status >= 500 ? 'Error interno' : err.message });
});

const server = app.listen(PORT, () => console.log(`products-api listening on :${PORT} (db: ${label})`));

// Cerrar la conexión a la base de datos al detener el contenedor
for (const signal of ['SIGTERM', 'SIGINT']) {
  process.on(signal, () => server.close(() => { repo.close(); process.exit(0); }));
}
