package queue

import (
	"context"
	"errors"
	"fmt"
	"go.uber.org/zap"
	"modexcel/logs"
	"sync"
	"sync/atomic"
	"time"
)

type QTask struct {
	TaskID  string
	fn      func(taskId string, ctx context.Context) error
	cb      func(err error)
	Timeout time.Duration
	err     error
	ctx     context.Context
}

// ✅ 选项函数类型
type TaskOption func(*QTask)

// ✅ 设置回调
func WithCallback(cb func(err error)) TaskOption {
	return func(t *QTask) { t.cb = cb }
}

// ✅ 设置上下文
func WithContext(ctx context.Context) TaskOption {
	return func(t *QTask) { t.ctx = ctx }
}

// ✅ 设置超时
func WithTimeout(d time.Duration) TaskOption {
	return func(t *QTask) { t.Timeout = d }
}

// ✅ 构造函数
func NewTask(taskID string, fn func(string, context.Context) error, opts ...TaskOption) QTask {
	task := QTask{
		TaskID: taskID,
		fn:     fn,
		ctx:    context.Background(), // 默认上下文
	}
	for _, opt := range opts {
		opt(&task)
	}
	return task
}

type Queue struct {
	tasks  chan QTask
	wg     sync.WaitGroup // 表示有多少个任务在执行
	closed atomic.Bool
}

func NewQueue(queueSize, workerSize int) *Queue {
	q := &Queue{
		tasks: make(chan QTask, queueSize),
	}
	q.StartQueue(workerSize)
	return q
}

// 启动

func (q *Queue) StartQueue(taskNum int) {
	if q.closed.Load() {
		logs.Logger.Info("任务队列启动失败", zap.Bool("Queue.Closed", true))
		return
	}
	for i := 0; i < taskNum; i++ {
		go q.worker(i)
	}
}

func (q *Queue) Wait() {
	q.wg.Wait()
}

func (q *Queue) Close() {
	if q.closed.CompareAndSwap(false, true) {
		close(q.tasks)
	}
}

func (q *Queue) ShutDone() {
	q.Wait()
	q.Close()
	time.Sleep(time.Second * 2)
	logs.Logger.Info("任务队列已经关闭")
}

func (q *Queue) worker(workerId int) {
	logs.Logger.Info(fmt.Sprintf("worker %d 启动，正在拉取任务......", workerId))
	for task := range q.tasks {
		func() {
			defer func() {
				q.wg.Done()
				if r := recover(); r != nil {
					logs.Logger.Error("worker panic", zap.Int("worker_id", workerId), zap.Any("panic", r))
				}
			}()
			defer func() {
				if task.cb != nil {
					task.cb(task.err)
				}

			}()
			execCtx := task.ctx
			if task.Timeout > 0 {
				var cancel context.CancelFunc
				execCtx, cancel = context.WithTimeout(task.ctx, task.Timeout)
				defer cancel() // 释放资源
			}

			if err := task.fn(task.TaskID, execCtx); err != nil {
				task.err = err
				if errors.Is(err, context.DeadlineExceeded) {
					logs.Logger.Info("任务执行超时", zap.Int("worker_id", workerId), zap.String("task_id", task.TaskID), zap.Error(err))
				} else {
					logs.Logger.Info("任务执行失败", zap.Int("worker_id", workerId), zap.String("task_id", task.TaskID), zap.Error(err))
				}

			}
		}()
	}
}

func (q *Queue) Submit(ctx context.Context, task QTask) error {
	if q.closed.Load() {
		return fmt.Errorf("队列已经关闭")
	}
	select {
	case <-ctx.Done():
		return fmt.Errorf("任务分发超时")
	case q.tasks <- task:
		q.wg.Add(1)
		logs.Logger.Info("任务开始执行", zap.String("task_id", task.TaskID))
		return nil

	}
}
