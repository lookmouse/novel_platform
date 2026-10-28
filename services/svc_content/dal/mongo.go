// services/svc_content/dal/mongo_dal.go
package dal

import (
	"context"
	"errors"
	"novel_platform/svc_content/model"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoDal interface {
	GetChapterContent(ctx context.Context, hexId string) (string, error)
	CreateChapter(ctx context.Context, content string) (string, error)
	UpdateChapter(ctx context.Context, hexId string, content string) error
	BindChapterId(ctx context.Context, hexId string, chapterId int64) error
}

type mongoDal struct {
	col *mongo.Collection // 指向 chapter_contents 集合
}

func NewMongoDal(db *mongo.Database) MongoDal {
	return &mongoDal{
		col: db.Collection("chapter_content"),
	}
}

func (m *mongoDal) GetChapterContent(ctx context.Context, hexId string) (string, error) {
	// 1. 将字符串 ID 转换为 MongoDB 的 ObjectId
	log.Infof("hexId: %s", hexId)
	objID, err := primitive.ObjectIDFromHex(hexId)
	log.Infof("objID: %s", objID)
	if err != nil {
		return "", err
	}
	// 2. 查询
	var result model.ChapterContent
	err = m.col.FindOne(ctx, bson.M{"_id": objID}).Decode(&result)
	if err != nil {
		return "", err
	}
	return result.Content, nil
}

func (m *mongoDal) CreateChapter(ctx context.Context, content string) (string, error) {
	chapter := &model.ChapterContent{
		Content: content,
	}
	//执行插入——注：collection.InsertOne 成功后，它会返回一个 InsertOneResult 结构体。而不是定义的结构体
	result, err := m.col.InsertOne(ctx, chapter)
	if err != nil {
		return "", err
	}
	//断言是否是primitive.ObjectID（MongoDB 官方驱动定义的一种特定数据类型，十二字节的二进制数组）
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		//.Hex方法将primitive.ObjectID类型转为十六进制字符串
		return oid.Hex(), nil
	}
	return "", errors.New("无法将插入的Id转为ObjectID")
}

func (m *mongoDal) UpdateChapter(ctx context.Context, hexId string, content string) error {
	objID, err := primitive.ObjectIDFromHex(hexId)
	if err != nil {
		return err
	}
	_, err = m.col.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"content": content}})
	return err
}

func (m *mongoDal) BindChapterId(ctx context.Context, hexId string, chapterId int64) error {
	objID, err := primitive.ObjectIDFromHex(hexId)
	if err != nil {
		return err
	}
	// 将 MySQL 生成的 chapter_id 更新回 MongoDB
	_, err = m.col.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"chapter_id": chapterId}})
	return err
}
