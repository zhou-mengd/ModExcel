package database

import (
	"context"
	"fmt"
	"modexcel/internal/model/entity"
	"net/url"
	"time"

	"modexcel/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDb struct {
	MongoClient          *mongo.Client
	MongoDB              *mongo.Database
	BatchOpCollection    *mongo.Collection
	TaskStatusCollection *mongo.Collection
	HistoryCollection    *mongo.Collection
	DbName               string
}

var Db *MongoDb

func InitMongo() error {
	cfg := config.GlobalConfig.Mongo
	userName := url.QueryEscape(cfg.Username)
	pwd := url.QueryEscape(cfg.Password)
	uri := fmt.Sprintf(
		"mongodb://%s:%s@%s:%d",
		userName,
		pwd,
		cfg.Host,
		cfg.Port,
	)
	// 如果不需要用户密码
	if userName == "" {
		uri = fmt.Sprintf(
			"mongodb://%s:%d",
			cfg.Host,
			cfg.Port)
	}
	fmt.Println(uri)
	clientOptions := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(50). // 最大连接数
		SetMinPoolSize(5).  // 最小连接数
		SetMaxConnIdleTime(30 * time.Minute)

	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)
	if err != nil {
		return err
	}
	MongoDB := client.Database(cfg.ExcelDb)
	coloc := MongoDB.Collection("batch_operations")
	Tcoloc := MongoDB.Collection("mod_task_status")
	Hcoloc := MongoDB.Collection("mod_history")
	Db = &MongoDb{
		MongoClient:          client,
		MongoDB:              MongoDB,
		DbName:               cfg.ExcelDb,
		BatchOpCollection:    coloc,
		TaskStatusCollection: Tcoloc,
		HistoryCollection:    Hcoloc,
	}

	// 给 mod_task_status 集合创建 TTL 索引，24小时后自动过期删除任务状态
	indexModel := mongo.IndexModel{
		Keys:    map[string]interface{}{"created_at": 1},
		Options: options.Index().SetExpireAfterSeconds(86400), // 24小时
	}
	_, err = Tcoloc.Indexes().CreateOne(context.Background(), indexModel)
	if err != nil {
		return fmt.Errorf("failed to create TTL index: %v", err)
	}
	return nil
}

func Disconnect() error {
	return Db.MongoClient.Disconnect(context.Background())
}

func GetDataBase(database string) *mongo.Database {
	return Db.MongoClient.Database(database)
}

func GetCollection(database, collecName string) *mongo.Collection {
	return GetDataBase(database).Collection(collecName)
}

func BatchOpCollection() *mongo.Collection {
	return Db.BatchOpCollection
}

func (m *MongoDb) InsertTask(ctx context.Context, task *entity.Task) error {
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}
	_, err := m.TaskStatusCollection.InsertOne(ctx, task)
	return err
}

func (m *MongoDb) FindTask(ctx context.Context, id string) (entity.Task, error) {
	var task entity.Task
	err := m.TaskStatusCollection.FindOne(ctx, map[string]interface{}{"task_id": id}).Decode(&task)
	if err != nil {
		return task, err
	}

	return task, nil
}

// UpStatus 修改任务状态
func (m *MongoDb) UpStatus(ctx context.Context, taskId, status string) error {
	_, err := m.TaskStatusCollection.UpdateOne(
		ctx,
		map[string]interface{}{"task_id": taskId},
		map[string]interface{}{
			"$set": map[string]interface{}{
				"status": status,
			},
		},
	)
	return err
}

// UpError 更新任务错误信息
func (m *MongoDb) UpError(ctx context.Context, taskId string, err string) error {
	_, err1 := m.TaskStatusCollection.UpdateOne(
		ctx,
		map[string]interface{}{"task_id": taskId},
		map[string]interface{}{
			"$set": map[string]interface{}{
				"status": entity.TaskStatusFailed,
				"err":    err,
			},
		},
	)
	return err1
}

func (m *MongoDb) DeleteTask(ctx context.Context, id string) error {
	_, err := m.TaskStatusCollection.DeleteOne(ctx, map[string]interface{}{"task_id": id})
	return err
}

func (m *MongoDb) GetAllPendingTask(ctx context.Context) ([]entity.Task, error) {
	cursor, err := m.TaskStatusCollection.Find(ctx, map[string]interface{}{"status": entity.TaskStatusPending})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []entity.Task
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (m *MongoDb) GetTaskNums() int {
	count, err := m.TaskStatusCollection.CountDocuments(context.Background(), map[string]interface{}{})
	if err != nil {
		return 0
	}
	return int(count)
}
