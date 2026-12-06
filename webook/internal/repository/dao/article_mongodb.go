// Author: Lutong.li
package dao

import (
	"context"
	"time"

	"github.com/bwmarrin/snowflake"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ArticleMongoInterfance interface {
}
type ArticleMongoDBDAO struct {
	client         *mongo.Client
	database       *mongo.Database
	collection     *mongo.Collection
	livecollection *mongo.Collection
	node           *snowflake.Node
}

func NewArticleMongoDBDAO(db *mongo.Database, node *snowflake.Node) *ArticleMongoDBDAO {
	return &ArticleMongoDBDAO{
		collection:     db.Collection("article"),
		livecollection: db.Collection("livearticle"),
		node:           node,
	}
}

func (m *ArticleMongoDBDAO) Insert(ctx context.Context, art Article) (int64, error) {
	id := m.node.Generate().Int64()
	art.Id = id
	//res, err := m.collection.InsertOne(ctx, art)
	//if err != nil {
	//	return 0, err
	//}
	//return res.InsertedID.(int64), nil

	_, err := m.collection.InsertOne(ctx, art)
	if err != nil {
		return 0, err
	}
	return id, nil

}

func (m *ArticleMongoDBDAO) Sync(ctx context.Context, art Article) (int64, error) {
	var (
		id  = art.Id
		err error
	)
	if id > 0 {
		err = m.UpdateById(ctx, art)
	} else {
		id, err = m.Insert(ctx, art)
	}
	if err != nil {
		return 0, err
	}

	// 操作线上库
	now := time.Now().UnixMilli()
	update := bson.E{"$set", art}
	upset := bson.E{"$setOnInsert", bson.D{bson.E{Key: "ctime", Value: now}}}
	filter := bson.M{"_id": id}
	r_, err := m.liveCol.InsertOne(ctx, filter, bson.D{update, upset}, options.Update().SetUpsert(true))
	return id, err

}
