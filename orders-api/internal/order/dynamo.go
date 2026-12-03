// CRUD de pedidos en Amazon DynamoDB (DB_BACKEND=dynamodb).
// La tabla tiene una sola clave: "pk" (String). Cada pedido es un ítem con
// pk="ORDER#<id>" y un ítem especial pk="COUNTER" guarda el último ID usado.
package order

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"                             // aws: helpers (aws.String, etc.)
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue" // attributevalue: struct de Go <-> ítem de DynamoDB
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"                // dynamodb: cliente del servicio
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"          // types: tipos de la API (AttributeValue, errores, etc.)
)

const (
	orderPrefix = "ORDER#"  // prefijo de la clave de cada pedido
	counterPK   = "COUNTER" // ítem que lleva el contador de IDs
	timeLayout  = "2006-01-02 15:04:05"
	opTimeout   = 10 * time.Second // tiempo máximo por llamada a DynamoDB
)

// item es un pedido tal como se guarda en DynamoDB (mismos campos que en SQLite + pk)
type item struct {
	PK        string  `dynamodbav:"pk"`
	ID        int64   `dynamodbav:"id"`
	Customer  string  `dynamodbav:"customer"`
	Product   string  `dynamodbav:"product"`
	Quantity  int     `dynamodbav:"quantity"`
	Total     float64 `dynamodbav:"total"`
	Status    string  `dynamodbav:"status"`
	CreatedAt string  `dynamodbav:"created_at"`
	UpdatedAt string  `dynamodbav:"updated_at"`
}

func (it item) toOrder() Order {
	return Order{ID: it.ID, Customer: it.Customer, Product: it.Product, Quantity: it.Quantity,
		Total: it.Total, Status: it.Status, CreatedAt: it.CreatedAt, UpdatedAt: it.UpdatedAt}
}

// DynamoRepository guarda los pedidos en una tabla de DynamoDB
type DynamoRepository struct {
	client *dynamodb.Client
	table  string
}

// orderKey arma la clave primaria de un pedido: {"pk": "ORDER#<id>"}
func orderKey(id int64) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: orderPrefix + strconv.FormatInt(id, 10)},
	}
}

// now devuelve la hora actual en UTC con el mismo formato que datetime('now') de SQLite
func now() string { return time.Now().UTC().Format(timeLayout) }

// isConditionFailed indica si falló una ConditionExpression (el ítem no existe)
func isConditionFailed(err error) bool {
	var ccf *types.ConditionalCheckFailedException
	return errors.As(err, &ccf)
}

// NewDynamoRepository usa una tabla que ya existe. Si createTable es true
// (solo para pruebas locales con DYNAMODB_ENDPOINT) la crea si no existe.
func NewDynamoRepository(client *dynamodb.Client, table string, createTable bool) (*DynamoRepository, error) {
	r := &DynamoRepository{client: client, table: table}
	if createTable {
		if err := r.ensureTable(); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// ensureTable crea la tabla (clave "pk" String, on-demand) y espera a que esté activa
func (r *DynamoRepository) ensureTable() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, err := r.client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:            aws.String(r.table),
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String("pk"), AttributeType: types.ScalarAttributeTypeS}},
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String("pk"), KeyType: types.KeyTypeHash}},
		BillingMode:          types.BillingModePayPerRequest,
	})
	var inUse *types.ResourceInUseException
	if err != nil && !errors.As(err, &inUse) { // ResourceInUse = la tabla ya existe
		return fmt.Errorf("create table %s: %w", r.table, err)
	}
	return dynamodb.NewTableExistsWaiter(r.client).Wait(ctx,
		&dynamodb.DescribeTableInput{TableName: aws.String(r.table)}, time.Minute)
}

// READ (Scan): List devuelve todos los pedidos ordenados por ID
func (r *DynamoRepository) List() ([]Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	orders := []Order{}
	// El paginador sigue pidiendo páginas mientras haya LastEvaluatedKey
	p := dynamodb.NewScanPaginator(r.client, &dynamodb.ScanInput{
		TableName:                 aws.String(r.table),
		FilterExpression:          aws.String("begins_with(pk, :prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":prefix": &types.AttributeValueMemberS{Value: orderPrefix}},
	})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		var items []item
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &items); err != nil {
			return nil, err
		}
		for _, it := range items {
			orders = append(orders, it.toOrder())
		}
	}
	// DynamoDB no garantiza orden en un Scan: se ordena aquí como el ORDER BY id de SQLite
	sort.Slice(orders, func(i, j int) bool { return orders[i].ID < orders[j].ID })
	return orders, nil
}

// READ (GetItem): Get busca un pedido por ID
func (r *DynamoRepository) Get(id int64) (Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(r.table),
		Key:            orderKey(id),
		ConsistentRead: aws.Bool(true), // lee lo último escrito (como SQLite)
	})
	if err != nil {
		return Order{}, err
	}
	if out.Item == nil {
		return Order{}, ErrNotFound
	}
	var it item
	if err := attributevalue.UnmarshalMap(out.Item, &it); err != nil {
		return Order{}, err
	}
	return it.toOrder(), nil
}

// nextID suma 1 al contador de forma atómica (UpdateItem ADD) y devuelve el nuevo valor
func (r *DynamoRepository) nextID(ctx context.Context) (int64, error) {
	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(r.table),
		Key:                       map[string]types.AttributeValue{"pk": &types.AttributeValueMemberS{Value: counterPK}},
		UpdateExpression:          aws.String("ADD seq :one"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":one": &types.AttributeValueMemberN{Value: "1"}},
		ReturnValues:              types.ReturnValueUpdatedNew,
	})
	if err != nil {
		return 0, err
	}
	var c struct {
		Seq int64 `dynamodbav:"seq"`
	}
	if err := attributevalue.UnmarshalMap(out.Attributes, &c); err != nil {
		return 0, err
	}
	return c.Seq, nil
}

// CREATE (PutItem): Create guarda un pedido nuevo con estado "pending"
func (r *DynamoRepository) Create(in CreateInput) (Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	id, err := r.nextID(ctx)
	if err != nil {
		return Order{}, err
	}
	ts := now()
	it := item{PK: orderPrefix + strconv.FormatInt(id, 10), ID: id, Customer: in.Customer, Product: in.Product,
		Quantity: in.Quantity, Total: in.Total, Status: "pending", CreatedAt: ts, UpdatedAt: ts}
	av, err := attributevalue.MarshalMap(it)
	if err != nil {
		return Order{}, err
	}
	// La condición evita pisar un pedido que ya tenga ese ID
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.table),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(pk)"),
	})
	if err != nil {
		return Order{}, err
	}
	return it.toOrder(), nil
}

// UPDATE (UpdateItem): UpdateStatus cambia el estado de un pedido
func (r *DynamoRepository) UpdateStatus(id int64, status string) (Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	// "status" es palabra reservada en DynamoDB: se usa el alias #s
	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                aws.String(r.table),
		Key:                      orderKey(id),
		UpdateExpression:         aws.String("SET #s = :s, updated_at = :u"),
		ConditionExpression:      aws.String("attribute_exists(pk)"), // si no existe -> ErrNotFound
		ExpressionAttributeNames: map[string]string{"#s": "status"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":s": &types.AttributeValueMemberS{Value: status},
			":u": &types.AttributeValueMemberS{Value: now()},
		},
		ReturnValues: types.ReturnValueAllNew,
	})
	if isConditionFailed(err) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}
	var it item
	if err := attributevalue.UnmarshalMap(out.Attributes, &it); err != nil {
		return Order{}, err
	}
	return it.toOrder(), nil
}

// DELETE (DeleteItem): Delete elimina un pedido
func (r *DynamoRepository) Delete(id int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:           aws.String(r.table),
		Key:                 orderKey(id),
		ConditionExpression: aws.String("attribute_exists(pk)"), // si no existe -> ErrNotFound
	})
	if isConditionFailed(err) {
		return ErrNotFound
	}
	return err
}
