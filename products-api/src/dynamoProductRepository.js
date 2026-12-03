// Repositorio DynamoDB: misma interfaz async que el repositorio SQLite (list, get, create, update, remove).
// Credenciales: cadena por defecto del AWS SDK v3 (rol de la tarea ECS). Nunca se escriben claves en el código.
import { CreateTableCommand, DynamoDBClient, ResourceInUseException } from '@aws-sdk/client-dynamodb';
import {
  DeleteCommand, DynamoDBDocumentClient, GetCommand, PutCommand, ScanCommand, UpdateCommand,
} from '@aws-sdk/lib-dynamodb';

// Diseño de items: pk="PRODUCT#<id>" para cada producto y pk="COUNTER" para el contador de ids
const PREFIX = 'PRODUCT#';
const COUNTER_KEY = { pk: 'COUNTER' };
const productKey = (id) => ({ pk: `${PREFIX}${id}` });

// Fecha en UTC con el mismo formato que datetime('now') de SQLite: 'YYYY-MM-DD HH:MM:SS'
const now = () => new Date().toISOString().replace('T', ' ').slice(0, 19);

// Quita la pk y deja los campos en el mismo orden que SQLite (mismo JSON en las respuestas)
const toProduct = (item) => item && {
  id: item.id,
  name: item.name,
  description: item.description,
  price: item.price,
  stock: item.stock,
  created_at: item.created_at,
  updated_at: item.updated_at,
};

export async function createDynamoProductRepository({
  table = process.env.DYNAMODB_TABLE ?? 'products_table',
  region = process.env.AWS_REGION ?? 'us-east-1',
  endpoint = process.env.DYNAMODB_ENDPOINT, // solo para pruebas locales (ej. moto o DynamoDB Local)
} = {}) {
  const client = new DynamoDBClient({ region, ...(endpoint ? { endpoint } : {}) });
  const doc = DynamoDBDocumentClient.from(client, { marshallOptions: { removeUndefinedValues: true } });

  // En AWS la tabla ya existe (creada por la infraestructura). Solo se crea en pruebas locales.
  if (endpoint) {
    try {
      await client.send(new CreateTableCommand({
        TableName: table,
        AttributeDefinitions: [{ AttributeName: 'pk', AttributeType: 'S' }],
        KeySchema: [{ AttributeName: 'pk', KeyType: 'HASH' }],
        BillingMode: 'PAY_PER_REQUEST',
      }));
    } catch (err) {
      if (!(err instanceof ResourceInUseException)) throw err;
    }
  }

  const get = async (id) => {
    const { Item } = await doc.send(new GetCommand({ TableName: table, Key: productKey(id) }));
    return toProduct(Item);
  };

  // Id incremental con un contador atómico (UpdateCommand ADD)
  const nextId = async () => {
    const { Attributes } = await doc.send(new UpdateCommand({
      TableName: table,
      Key: COUNTER_KEY,
      UpdateExpression: 'ADD #seq :one',
      ExpressionAttributeNames: { '#seq': 'seq' },
      ExpressionAttributeValues: { ':one': 1 },
      ReturnValues: 'UPDATED_NEW',
    }));
    return Number(Attributes.seq);
  };

  return {
    // READ: Scan de los items con pk que empieza por "PRODUCT#", ordenados por id
    async list() {
      const items = [];
      let ExclusiveStartKey;
      do {
        const page = await doc.send(new ScanCommand({
          TableName: table,
          FilterExpression: 'begins_with(pk, :prefix)',
          ExpressionAttributeValues: { ':prefix': PREFIX },
          ExclusiveStartKey,
        }));
        items.push(...(page.Items ?? []));
        ExclusiveStartKey = page.LastEvaluatedKey;
      } while (ExclusiveStartKey);
      return items.map(toProduct).sort((a, b) => a.id - b.id);
    },
    get,
    // CREATE: nuevo id del contador y PutCommand que no sobrescribe un item existente
    async create(data) {
      const id = await nextId();
      const timestamp = now();
      const product = { description: '', stock: 0, ...data, id, created_at: timestamp, updated_at: timestamp };
      await doc.send(new PutCommand({
        TableName: table,
        Item: { ...productKey(id), ...toProduct(product) },
        ConditionExpression: 'attribute_not_exists(pk)',
      }));
      return toProduct(product);
    },
    // UPDATE: mezcla los cambios con los datos actuales y guarda (solo si el producto sigue existiendo)
    async update(id, changes) {
      const current = await get(id);
      if (!current) return undefined;
      const { name, description, price, stock } = { ...current, ...changes };
      const { Attributes } = await doc.send(new UpdateCommand({
        TableName: table,
        Key: productKey(id),
        UpdateExpression: 'SET #name = :name, description = :description, price = :price, stock = :stock, updated_at = :updated_at',
        ConditionExpression: 'attribute_exists(pk)',
        ExpressionAttributeNames: { '#name': 'name' }, // "name" es palabra reservada en DynamoDB
        ExpressionAttributeValues: { ':name': name, ':description': description, ':price': price, ':stock': stock, ':updated_at': now() },
        ReturnValues: 'ALL_NEW',
      })).catch((err) => {
        if (err.name === 'ConditionalCheckFailedException') return {}; // borrado entre la lectura y la escritura
        throw err;
      });
      return toProduct(Attributes);
    },
    // DELETE: devuelve true si el item existía
    async remove(id) {
      const { Attributes } = await doc.send(new DeleteCommand({
        TableName: table, Key: productKey(id), ReturnValues: 'ALL_OLD',
      }));
      return Attributes !== undefined;
    },
    close: () => client.destroy(),
  };
}
