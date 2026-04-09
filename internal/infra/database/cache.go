package database

import (
	"context"
	"fmt"
	"go.uber.org/zap"
	"modexcel/internal/model/entity"
	"modexcel/logs"
	"sync"
)

type TaskCache struct {
	task map[string]*entity.Task
	mu   sync.Mutex
}

func NewTaskCache() *TaskCache {
	return &TaskCache{
		task: make(map[string]*entity.Task),
	}
}

func (c *TaskCache) InsertTask(ctx context.Context, task *entity.Task) error {
	if task == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.task[task.TaskId]; ok {
		logs.Logger.Info("重复任务提交", zap.String("taskId", task.TaskId))
		return nil
	}
	if err := Db.InsertTask(ctx, task); err != nil {
		return err
	}
	c.task[task.TaskId] = task

	return nil
}

func (c *TaskCache) UpStatus(ctx context.Context, taskId, status string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, ok := c.task[taskId]
	if !ok {
		return fmt.Errorf("不存在该任务%s，任务已经过时", taskId)
	}
	t.Status = status
	if err := Db.UpStatus(ctx, taskId, status); err != nil {
		return err
	}
	// c.task[taskId] = t
	return nil
}

func (c *TaskCache) DeleteTask(ctx context.Context, Id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.task, Id)
	return nil
}

func (c *TaskCache) UpError(ctx context.Context, taskId string, err string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, ok := c.task[taskId]
	if !ok {
		return fmt.Errorf("不存在该任务%s，任务已经过时", taskId)
	}
	t.Err = err
	if err := Db.UpError(ctx, taskId, err); err != nil {
		return err
	}
	// c.task[taskId] = t
	return nil
}

func (c *TaskCache) FindTask(ctx context.Context, Id string) (entity.Task, error) {
	var t entity.Task
	if t1, ok := c.task[Id]; !ok {
		// 查数据库
		t2, err := Db.FindTask(ctx, Id)
		if err != nil {
			return t, fmt.Errorf("不存在该任务%s，任务已经过时", Id)
		}
		t = t2
	}else {
		t = *t1
		
	}
	return t, nil
}

func (c *TaskCache) GetAllPendingTask(ctx context.Context) ([]entity.Task, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	tasks := make([]entity.Task, 0, len(c.task))
	for _, task := range c.task {
		// 深拷贝
		if task.Status != entity.TaskStatusPending {
			continue
		}
		t := *task
		tasks = append(tasks, t)
	}
	return tasks, nil

}

func (c *TaskCache) GetTaskNums() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.task)
}
