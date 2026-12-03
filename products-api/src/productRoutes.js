import { Router } from 'express'; // Express Router: agrupa las rutas del CRUD

// Reglas de validación de cada campo
const FIELDS = {
  name: (v) => typeof v === 'string' && v.trim().length > 0 && v.length <= 100,
  description: (v) => typeof v === 'string' && v.length <= 1000,
  price: (v) => typeof v === 'number' && Number.isFinite(v) && v >= 0,
  stock: (v) => Number.isInteger(v) && v >= 0,
};

// Valida el body. Devuelve { data } o { error }. Con partial=true los campos son opcionales (para actualizar).
export function validateProduct(body, { partial = false } = {}) {
  if (!body || typeof body !== 'object' || Array.isArray(body)) return { error: 'El cuerpo debe ser un objeto JSON' };
  const data = {};
  for (const [field, isValid] of Object.entries(FIELDS)) {
    if (body[field] === undefined) continue;
    if (!isValid(body[field])) return { error: `Campo inválido: ${field}` };
    data[field] = typeof body[field] === 'string' ? body[field].trim() : body[field];
  }
  if (!partial && (data.name === undefined || data.price === undefined)) {
    return { error: 'name y price son obligatorios' };
  }
  if (Object.keys(data).length === 0) return { error: 'No hay campos para actualizar' };
  return { data };
}

// Lee el id de la URL y valida que sea un número positivo
function parseId(req, res) {
  const id = Number(req.params.id);
  if (!Number.isInteger(id) || id <= 0) {
    res.status(400).json({ error: 'id inválido' });
    return null;
  }
  return id;
}

// El repositorio es async (SQLite o DynamoDB). Express 5 envía los errores de las promesas al manejador de errores.
export function productRoutes(repo) {
  const router = Router();
  const notFound = (res, id) => res.status(404).json({ error: `Producto ${id} no encontrado` });

  // CRUD - READ: listar productos (Express router.get)
  router.get('/', async (_req, res) => res.json(await repo.list()));

  // CRUD - READ: buscar producto por ID (Express router.get)
  router.get('/:id', async (req, res) => {
    const id = parseId(req, res);
    if (id === null) return;
    const product = await repo.get(id);
    return product ? res.json(product) : notFound(res, id);
  });

  // CRUD - CREATE: registrar producto (Express router.post)
  router.post('/', async (req, res) => {
    const { data, error } = validateProduct(req.body);
    if (error) return res.status(422).json({ error });
    res.status(201).json(await repo.create(data));
  });

  // CRUD - UPDATE: actualizar producto (Express router.put)
  router.put('/:id', async (req, res) => {
    const id = parseId(req, res);
    if (id === null) return;
    const { data, error } = validateProduct(req.body, { partial: true });
    if (error) return res.status(422).json({ error });
    const product = await repo.update(id, data);
    return product ? res.json(product) : notFound(res, id);
  });

  // CRUD - DELETE: eliminar producto (Express router.delete)
  router.delete('/:id', async (req, res) => {
    const id = parseId(req, res);
    if (id === null) return;
    return (await repo.remove(id)) ? res.status(204).end() : notFound(res, id);
  });

  return router;
}
