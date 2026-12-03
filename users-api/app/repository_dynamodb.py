# Implementación DynamoDB del repositorio de usuarios (tabla con una sola clave "pk").
# Diseño de ítems:
#   pk="USER#<id>"     -> usuario (id numérico, name, email, password_hash, created_at, updated_at)
#   pk="COUNTER"       -> contador atómico para generar ids incrementales
#   pk="EMAIL#<email>" -> "candado" que garantiza que el email sea único
from datetime import datetime, timezone

from boto3.dynamodb.conditions import Attr

from .errors import EmailAlreadyRegistered
from .schemas import UserCreate, UserUpdate
from .security import hash_password

USER_PREFIX = "USER#"
EMAIL_PREFIX = "EMAIL#"
COUNTER_PK = "COUNTER"
PUBLIC_FIELDS = ("id", "name", "email", "created_at", "updated_at")
# Reintentos si otro proceso modifica el mismo usuario a la vez
MAX_RETRIES = 3


def _user_pk(user_id: int) -> str:
    return f"{USER_PREFIX}{user_id}"


def _email_pk(email: str) -> str:
    return f"{EMAIL_PREFIX}{email.lower()}"


# Misma fecha que datetime('now') de SQLite: 'YYYY-MM-DD HH:MM:SS' en UTC
def _now() -> str:
    return datetime.now(timezone.utc).strftime("%Y-%m-%d %H:%M:%S")


# Quita pk y password_hash; DynamoDB devuelve los números como Decimal
def _public(item: dict) -> dict:
    out = {k: item[k] for k in PUBLIC_FIELDS}
    out["id"] = int(out["id"])
    return out


# Lectura completa del ítem (incluye password_hash, solo para uso interno)
def _get_item(table, user_id: int) -> dict | None:
    return table.get_item(Key={"pk": _user_pk(user_id)}, ConsistentRead=True).get("Item")


# Motivos de cancelación de TransactWriteItems (uno por operación, en orden)
def _cancel_codes(error) -> list[str]:
    return [r.get("Code", "None") for r in error.response.get("CancellationReasons", [])]


# READ (Scan): todos los usuarios, ordenados por id y sin password_hash
def list_users(table) -> list[dict]:
    kwargs = {
        "FilterExpression": Attr("pk").begins_with(USER_PREFIX),
        "ProjectionExpression": "#id, #name, email, created_at, updated_at",
        "ExpressionAttributeNames": {"#id": "id", "#name": "name"},
    }
    users = []
    while True:
        page = table.scan(**kwargs)
        users.extend(_public(item) for item in page.get("Items", []))
        if "LastEvaluatedKey" not in page:
            break
        kwargs["ExclusiveStartKey"] = page["LastEvaluatedKey"]
    return sorted(users, key=lambda u: u["id"])


# READ (GetItem): un usuario por ID
def get_user(table, user_id: int) -> dict | None:
    item = _get_item(table, user_id)
    return _public(item) if item else None


# CREATE: id con contador atómico (UpdateItem ADD) y, en una sola transacción,
# el usuario y el candado del email (falla si el email ya está registrado)
def create_user(table, data: UserCreate) -> dict:
    client = table.meta.client
    # Comprobación previa (barata) para no gastar ids con emails repetidos;
    # la garantía real la da la condición de la transacción.
    if "Item" in table.get_item(Key={"pk": _email_pk(data.email)}, ConsistentRead=True):
        raise EmailAlreadyRegistered()
    counter = table.update_item(
        Key={"pk": COUNTER_PK},
        UpdateExpression="ADD #value :one",
        ExpressionAttributeNames={"#value": "value"},
        ExpressionAttributeValues={":one": 1},
        ReturnValues="UPDATED_NEW",
    )
    user_id = int(counter["Attributes"]["value"])
    email = data.email.lower()
    now = _now()
    item = {
        "pk": _user_pk(user_id),
        "id": user_id,
        "name": data.name,
        "email": email,
        "password_hash": hash_password(data.password),
        "created_at": now,
        "updated_at": now,
    }
    try:
        client.transact_write_items(
            TransactItems=[
                {
                    "Put": {
                        "TableName": table.name,
                        "Item": item,
                        "ConditionExpression": "attribute_not_exists(pk)",
                    }
                },
                {
                    "Put": {
                        "TableName": table.name,
                        "Item": {"pk": _email_pk(email), "user_id": user_id},
                        "ConditionExpression": "attribute_not_exists(pk)",
                    }
                },
            ]
        )
    except client.exceptions.TransactionCanceledException as e:
        if _cancel_codes(e)[1:2] == ["ConditionalCheckFailed"]:
            raise EmailAlreadyRegistered()
        raise
    return _public(item)


# UPDATE: modifica el usuario; si cambia el email, en la misma transacción se crea
# el candado nuevo y se borra el anterior
def update_user(table, user_id: int, data: UserUpdate) -> dict | None:
    client = table.meta.client
    fields = data.model_dump(exclude_none=True)
    if "email" in fields:
        fields["email"] = fields["email"].lower()
    if "password" in fields:
        fields["password_hash"] = hash_password(fields.pop("password"))

    for _ in range(MAX_RETRIES):
        current = _get_item(table, user_id)
        if current is None:
            return None
        if not fields:
            return _public(current)

        old_email = current["email"]
        values = {**fields, "updated_at": _now()}
        # Los nombres de atributo vienen del modelo, no del usuario: es seguro.
        names = {f"#f{i}": col for i, col in enumerate(values)}
        expr_values = {f":v{i}": val for i, val in enumerate(values.values())}
        expr_values[":old_email"] = old_email
        transact = [
            {
                "Update": {
                    "TableName": table.name,
                    "Key": {"pk": _user_pk(user_id)},
                    "UpdateExpression": "SET " + ", ".join(f"#f{i} = :v{i}" for i in range(len(values))),
                    # Solo si el usuario existe y nadie cambió su email mientras tanto
                    "ConditionExpression": "attribute_exists(pk) AND email = :old_email",
                    "ExpressionAttributeNames": names,
                    "ExpressionAttributeValues": expr_values,
                }
            }
        ]
        new_email = fields.get("email")
        if new_email is not None and new_email != old_email:
            transact += [
                {
                    "Put": {
                        "TableName": table.name,
                        "Item": {"pk": _email_pk(new_email), "user_id": user_id},
                        "ConditionExpression": "attribute_not_exists(pk)",
                    }
                },
                {
                    "Delete": {
                        "TableName": table.name,
                        "Key": {"pk": _email_pk(old_email)},
                        "ConditionExpression": "attribute_not_exists(pk) OR user_id = :uid",
                        "ExpressionAttributeValues": {":uid": user_id},
                    }
                },
            ]
        try:
            client.transact_write_items(TransactItems=transact)
        except client.exceptions.TransactionCanceledException as e:
            codes = _cancel_codes(e)
            if codes[1:2] == ["ConditionalCheckFailed"]:
                raise EmailAlreadyRegistered()
            if codes[:1] == ["ConditionalCheckFailed"]:
                continue  # el usuario cambió o se borró: se vuelve a leer
            raise
        return get_user(table, user_id)
    raise RuntimeError(f"No se pudo actualizar el usuario {user_id} por cambios concurrentes")


# DELETE: borra el usuario y su candado de email en una transacción
def delete_user(table, user_id: int) -> bool:
    client = table.meta.client
    for _ in range(MAX_RETRIES):
        current = _get_item(table, user_id)
        if current is None:
            return False
        try:
            client.transact_write_items(
                TransactItems=[
                    {
                        "Delete": {
                            "TableName": table.name,
                            "Key": {"pk": _user_pk(user_id)},
                            "ConditionExpression": "attribute_exists(pk) AND email = :email",
                            "ExpressionAttributeValues": {":email": current["email"]},
                        }
                    },
                    {
                        "Delete": {
                            "TableName": table.name,
                            "Key": {"pk": _email_pk(current["email"])},
                            "ConditionExpression": "attribute_not_exists(pk) OR user_id = :uid",
                            "ExpressionAttributeValues": {":uid": user_id},
                        }
                    },
                ]
            )
        except client.exceptions.TransactionCanceledException as e:
            if _cancel_codes(e)[:1] == ["ConditionalCheckFailed"]:
                continue  # el usuario cambió o se borró: se vuelve a leer
            raise
        return True
    raise RuntimeError(f"No se pudo eliminar el usuario {user_id} por cambios concurrentes")
