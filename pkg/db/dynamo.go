package db

import (
	"context"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const TableName = "MiniMixSubscriptions"

type Subscription struct {
	PubKey         string `dynamodbav:"PubKey"`         // Primary Key (Base64)
	ExpiresAt      int64  `dynamodbav:"ExpiresAt"`      // Unix Timestamp (Subscription Expiry)
	Nonce          string `dynamodbav:"Nonce"`          // Challenge Nonce
	NonceExpiresAt int64  `dynamodbav:"NonceExpiresAt"` // Unix Timestamp
}

type DynamoClient struct {
	Client *dynamodb.Client
}

func NewDynamoClient(region, endpoint string) (*DynamoClient, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region),
	)
	if err != nil {
		return nil, err
	}

	svc := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})

	return &DynamoClient{Client: svc}, nil
}

// EnsureTable creates the table if it doesn't exist (Migration)
func (d *DynamoClient) EnsureTable() error {
	_, err := d.Client.DescribeTable(context.TODO(), &dynamodb.DescribeTableInput{
		TableName: aws.String(TableName),
	})

	if err == nil {
		log.Println("DynamoDB: Table exists.")
		return nil
	}

	// Assuming error means missing table (simplified)
	log.Println("DynamoDB: Creating table...")
	_, err = d.Client.CreateTable(context.TODO(), &dynamodb.CreateTableInput{
		TableName: aws.String(TableName),
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PubKey"), KeyType: types.KeyTypeHash},
		},
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PubKey"), AttributeType: types.ScalarAttributeTypeS},
		},
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
	})
	return err
}

func (d *DynamoClient) CreateSubscription(pubKey string) error {
	sub := Subscription{
		PubKey:    pubKey,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour).Unix(),
	}

	av, err := attributevalue.MarshalMap(sub)
	if err != nil {
		return err
	}

	_, err = d.Client.PutItem(context.TODO(), &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item:      av,
	})
	return err
}

func (d *DynamoClient) SetNonce(pubKey, nonce string) error {
	// We update the item with the nonce. If item doesn't exist, we create a temporary one?
	// Or we just Upsert.
	// We should probably just UpdateItem to set Nonce and NonceExpiresAt
	expiry := time.Now().Add(5 * time.Minute).Unix() // 5 min validity

	key, _ := attributevalue.MarshalMap(map[string]string{"PubKey": pubKey})

	update := aws.String("SET Nonce = :n, NonceExpiresAt = :e")
	exprAttrRaw := map[string]interface{}{
		":n": nonce,
		":e": expiry,
	}
	exprAttr, _ := attributevalue.MarshalMap(exprAttrRaw)

	_, err := d.Client.UpdateItem(context.TODO(), &dynamodb.UpdateItemInput{
		TableName:                 aws.String(TableName),
		Key:                       key,
		UpdateExpression:          update,
		ExpressionAttributeValues: exprAttr,
	})
	return err
}

func (d *DynamoClient) GetSubscription(pubKey string) (*Subscription, error) {
	key, err := attributevalue.MarshalMap(map[string]string{"PubKey": pubKey})
	if err != nil {
		return nil, err
	}

	resp, err := d.Client.GetItem(context.TODO(), &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key:       key,
	})
	if err != nil {
		return nil, err
	}

	if resp.Item == nil {
		return nil, nil // Not found
	}

	var sub Subscription
	err = attributevalue.UnmarshalMap(resp.Item, &sub)
	return &sub, err
}
