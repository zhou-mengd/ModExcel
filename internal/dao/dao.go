package dao

import (
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
	"modexcel/internal/model/dto"
	"modexcel/internal/model/entity"
	"modexcel/logs"
	"sync/atomic"
	"time"
)

type BatchOperationDao struct {
	BatchOperationCollection *mongo.Collection
	HistoryCollection        *mongo.Collection
	opts                     *options.FindOptions
	num                      int32
}

func NewBatchOperationDao(Bcollection1, Hcollection2 *mongo.Collection) *BatchOperationDao {
	return &BatchOperationDao{
		BatchOperationCollection: Bcollection1,
		HistoryCollection:        Hcollection2,
		opts:                     options.Find().SetProjection(bson.M{"_id": 1, "des": 1, "files": 1}),
	}
}

func (d *BatchOperationDao) InsertBatchOperation(op *entity.ExcelBatchOperation) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := d.BatchOperationCollection.InsertOne(ctx, op)
	return err
}

func (d *BatchOperationDao) DeleteBatchOperation(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	filter := bson.M{
		"_id": objId,
	}
	res, err := d.BatchOperationCollection.DeleteOne(ctx, filter)
	logs.Logger.Info("[DeleteBatchOperation] del", zap.Int64("nums", res.DeletedCount))
	return err
}

func (d *BatchOperationDao) UpdateBatchOperation(id string, op *entity.ExcelBatchOperation) error {
	if err := d.DeleteBatchOperation(id); err != nil {
		return err
	}
	if err := d.InsertBatchOperation(op); err != nil {
		return err
	}
	return nil
}

// 获取 BatchOperation 集合中所有数据
func (d *BatchOperationDao) GetAllBatchOperations() ([]*dto.OperationHistory, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	cursor, err := d.BatchOperationCollection.Find(ctx, bson.M{}, d.opts) // 空 filter = 全部
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []*dto.OperationHistory
	for cursor.Next(ctx) {
		var op dto.OperationHistory
		if err := cursor.Decode(&op); err != nil {
			return nil, err
		}
		results = append(results, &op)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (d *BatchOperationDao) FindOneBatchOperations(id string) (*entity.ExcelBatchOperation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	preId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("[FindOneBatchOperations] 转化ObjecID Filed %s", err.Error())
	}

	result := d.BatchOperationCollection.FindOne(ctx, bson.M{"_id": preId}) // 空 filter = 全部
	if result.Err() != nil {
		return nil, fmt.Errorf("[FindOneBatchOperations] 查找失败 Filed %s", result.Err().Error())
	}

	var op = &entity.ExcelBatchOperation{}
	if err := result.Decode(op); err != nil {
		return nil, fmt.Errorf("[FindOneBatchOperations] result decode failed%s", err.Error())
	}

	return op, nil
}

func (d *BatchOperationDao) InsertHistory(ctx context.Context, hist *entity.ExcelBatchOperationHist) error {
	if hist.CreatedAt.IsZero() {
		hist.CreatedAt = time.Now()
	}
	// 先查询数量
	count, err := d.HistoryCollection.CountDocuments(ctx, bson.D{})
	if err != nil {
		return fmt.Errorf("[InsertHistory] %w", err)
	}
	if hist.Des == "" {
		atomic.StoreInt32(&d.num, (d.num+1)%20)
		hist.Des = fmt.Sprintf("纪录%d", d.num)
	}
	if count < 20 {
		// 文档未满，直接插入

		_, err = d.HistoryCollection.InsertOne(ctx, hist)
		if err != nil {
			return fmt.Errorf("[InsertHistory] Failed,%w", err)
		}
	} else {
		// 文档已满，原子替换最老文档
		filter := bson.D{} // 可以加条件
		opts := options.FindOneAndReplace().
			SetSort(bson.D{{"created_at", 1}}). // 按最早创建时间排序
			SetReturnDocument(options.After)    // 返回替换后的文档（可选）

		result := d.HistoryCollection.FindOneAndReplace(ctx, filter, hist, opts)
		if result.Err() != nil {
			return fmt.Errorf("[InsertHistory] Failed,%w", result.Err())
		}
	}
	return nil
}

func (d *BatchOperationDao) GetHistory(ctx context.Context) ([]*entity.ExcelBatchOperationHist, error) {

	cursor, err := d.HistoryCollection.Find(ctx, bson.M{}, d.opts) // 空 filter = 全部
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var results []*entity.ExcelBatchOperationHist
	for cursor.Next(ctx) {
		var op entity.ExcelBatchOperationHist
		if err := cursor.Decode(&op); err != nil {
			return nil, err
		}
		results = append(results, &op)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (d *BatchOperationDao) DeleteHistory(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	filter := bson.M{
		"_id": objId,
	}
	res, err := d.HistoryCollection.DeleteOne(ctx, filter)
	logs.Logger.Info("[DeleteHistory] del", zap.Int64("nums", res.DeletedCount))
	return err
}
