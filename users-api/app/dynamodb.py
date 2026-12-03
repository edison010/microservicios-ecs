# Conexión a Amazon DynamoDB (solo se usa con DB_BACKEND=dynamodb).
import os

# boto3: SDK de AWS para Python. Las credenciales salen de la cadena por defecto
# (rol de la tarea ECS en AWS); nunca se escriben claves en el código.
import boto3

DYNAMODB_TABLE = os.getenv("DYNAMODB_TABLE", "users_table")
AWS_REGION = os.getenv("AWS_REGION", "us-east-1")
# Solo para pruebas locales (moto / DynamoDB Local). En AWS se deja vacío.
DYNAMODB_ENDPOINT = os.getenv("DYNAMODB_ENDPOINT") or None

_table = None


# Devuelve la tabla (se crea una sola vez y se comparte; boto3 es seguro entre hilos)
def get_table():
    global _table
    if _table is None:
        resource = boto3.resource("dynamodb", region_name=AWS_REGION, endpoint_url=DYNAMODB_ENDPOINT)
        _table = resource.Table(DYNAMODB_TABLE)
    return _table


# En AWS la tabla ya existe (la crea la infraestructura). Solo en pruebas locales
# (DYNAMODB_ENDPOINT definido) se crea si falta: clave de partición "pk" (String).
def init_table() -> None:
    table = get_table()
    if not DYNAMODB_ENDPOINT:
        return
    client = table.meta.client
    try:
        client.describe_table(TableName=DYNAMODB_TABLE)
    except client.exceptions.ResourceNotFoundException:
        client.create_table(
            TableName=DYNAMODB_TABLE,
            KeySchema=[{"AttributeName": "pk", "KeyType": "HASH"}],
            AttributeDefinitions=[{"AttributeName": "pk", "AttributeType": "S"}],
            BillingMode="PAY_PER_REQUEST",
        )
        client.get_waiter("table_exists").wait(TableName=DYNAMODB_TABLE)
