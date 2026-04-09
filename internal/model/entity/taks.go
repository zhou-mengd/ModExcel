package entity

import (
	"context"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type Task struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	TaskId    string             `bson:"task_id" json:"task_id"`
	Status    string             `bson:"status" json:"status"` // pending running failed success
	Err       string             `json:"err" bson:"err"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

const (
	TaskStatusPending   = "pending"
	TaskStatusRunning   = "running"
	TaskStatusCompleted = "completed"
	TaskStatusFailed    = "failed"
)

type TaskRepo interface {
	InsertTask(ctx context.Context, task *Task) error
	UpStatus(ctx context.Context, taskId, status string) error
	UpError(ctx context.Context, taskId string, err string) error
	DeleteTask(ctx context.Context, Id string) error
	FindTask(ctx context.Context, Id string) (Task, error)
	GetAllPendingTask(ctx context.Context) ([]Task, error)
	GetTaskNums() int
}
