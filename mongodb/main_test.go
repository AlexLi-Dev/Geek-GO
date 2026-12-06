// Author: Lutong.li
package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/bwmarrin/snowflake"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/event"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongo(t *testing.T) {
	uri := "mongodb://root:123456@localhost:27017/?authSource=admin"
	monitor := &event.CommandMonitor{
		//打印完整的请求命令
		Started: func(ctx context.Context, startedEvent *event.CommandStartedEvent) {
			fmt.Println(startedEvent.Command.String())
		},
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetMonitor(monitor))
	if err != nil {
		panic(err)
	}
	defer client.Disconnect(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx, nil); err != nil {
		panic(err)
	}
	mdb := client.Database("webook")
	fmt.Println("Connected to MongoDB!", mdb.Name())
	col := mdb.Collection("articles")
	col.Drop(context.Background())
	now := time.Now().Unix()
	resp, err := col.InsertOne(context.Background(), Article{
		Id:       "1",
		Title:    "我的标题",
		Content:  "我的内容",
		AuthorId: 12,
		Ctime:    now,
		Utime:    now,
	})
	if err != nil {
		t.Fatalf("InsertOne failed: %v", err) // 打印真实原因，而不是 panic
	}
	fmt.Println("Inserted ID:", resp.InsertedID)

	// FindOne 也一样
	//rest := col.FindOne(context.Background(), bson.M{"_id": 1})
	rest := col.FindOne(context.Background(), bson.M{"title": "我的标题"})
	if rest.Err() != nil {
		if rest.Err() == mongo.ErrNoDocuments {
			fmt.Println("No documents found")
		}
	}
	var res Article
	if err := rest.Decode(&res); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	fmt.Printf("查到的文章: %+v\n", res)

	sets := bson.D{bson.E{Key: "$set", Value: bson.D{bson.E{Key: "title",
		Value: "新的标题"},
		bson.E{Key: "content", Value: "新的内容"},
	}}}
	resup, err := col.UpdateMany(context.Background(), bson.M{"title": "我的标题"}, sets)
	if err != nil {
		t.Fatalf("UpdateOne failed: %v", err)
	}
	fmt.Println(resup.ModifiedCount)

	rest = col.FindOne(context.Background(), bson.M{"title": "新的标题"})
	if rest.Err() != nil {
		if rest.Err() == mongo.ErrNoDocuments {
			fmt.Println("No documents found")
		}
	}
	var res1 Article
	if err := rest.Decode(&res1); err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	fmt.Printf("查到的文章: %+v\n", res1)

	// 删除
	restdel, err := col.DeleteOne(context.Background(), bson.M{"title": "新的标题"})
	if err != nil {
		t.Fatalf("DeleteOne failed: %v", err)
	}
	fmt.Println(restdel.DeletedCount)

	filter := bson.M{
		"$or": bson.A{
			bson.M{"title": "我的标题"},
			bson.M{"title": "新的标题"},
		},
	}
	var res2 Article
	resFind := col.FindOne(context.Background(), filter).Decode(&res2)
	fmt.Println(resFind)

	col.Drop(context.Background()) // 放在最后，确保能执行到

	// Create a new Node with a Node number of 1
	node, err := snowflake.NewNode(1)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Generate a snowflake ID.
	id := node.Generate()

	// Print out the ID in a few different ways.
	fmt.Printf("Int64  ID: %d\n", id)
	fmt.Printf("String ID: %s\n", id)
	fmt.Printf("Base2  ID: %s\n", id.Base2())
	fmt.Printf("Base64 ID: %s\n", id.Base64())

	// Print out the ID's timestamp
	fmt.Printf("ID Time  : %d\n", id.Time())

	// Print out the ID's node number
	fmt.Printf("ID Node  : %d\n", id.Node())

	// Print out the ID's sequence number
	fmt.Printf("ID Step  : %d\n", id.Step())

	// Generate and print, all in one.
	fmt.Printf("ID       : %d\n", node.Generate().Int64())

}

type Article struct {
	Id       string `bson:"_id,omitempty"`
	Title    string `bson:"title,omitempty"`
	Content  string `bson:"content,omitempty"`
	AuthorId int64  `bson:"author_id,omitempty"`
	Status   string `bson:"status,omitempty"`
	Ctime    int64  `bson:"ctime,omitempty"`
	Utime    int64  `bson:"utime,omitempty"`
}
