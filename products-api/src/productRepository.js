// Repositorio SQLite: consultas SQL de productos. Los parámetros evitan inyección SQL.
// Expone la misma interfaz async que el repositorio DynamoDB (list, get, create, update, remove).
export function createProductRepository(db) {
  // Consultas preparadas
  const stmt = {
    list: db.prepare( // READ (SQL SELECT)
      'SELECT * FROM products ORDER BY id'),
    get: db.prepare( // READ (SQL SELECT por ID)
      'SELECT * FROM products WHERE id = ?'),
    insert: db.prepare( // CREATE (SQL INSERT)
      'INSERT INTO products (name, description, price, stock) VALUES (:name, :description, :price, :stock)',
    ),
    update: db.prepare( // UPDATE (SQL UPDATE)
      `
      UPDATE products
         SET name = :name, description = :description, price = :price, stock = :stock,
             updated_at = datetime('now')
       WHERE id = :id`),
    remove: db.prepare( // DELETE (SQL DELETE)
      'DELETE FROM products WHERE id = ?'),
  };

  return {
    list: async () => stmt.list.all(),
    get: async (id) => stmt.get.get(id),
    async create(data) {
      const { lastInsertRowid } = stmt.insert.run({ description: '', stock: 0, ...data });
      return stmt.get.get(lastInsertRowid);
    },
    // Mezcla los cambios con los datos actuales y guarda
    async update(id, changes) {
      const current = stmt.get.get(id);
      if (!current) return undefined;
      const { name, description, price, stock } = { ...current, ...changes };
      stmt.update.run({ id, name, description, price, stock });
      return stmt.get.get(id);
    },
    remove: async (id) => stmt.remove.run(id).changes > 0,
    close: () => db.close(),
  };
}
