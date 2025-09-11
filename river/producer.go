package river

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"go.lab.delay-task-producer/river/worker"
)

func ProducerExample() {
	ctx := context.Background()

	dbPool, err := pgxpool.New(ctx, "postgres://river:river@localhost:5445/river?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer dbPool.Close()

	//workers := river.NewWorkers()
	//if err := river.AddWorkerSafely(workers, &worker.RefundWorker{}); err != nil {
	//	panic("AddWorkerSafely got error:" + err.Error())
	//}

	//riverClient, err := river.NewClient(riverpgxv5.New(dbPool), &river.Config{
	//	Queues: map[string]river.QueueConfig{
	//		river.QueueDefault: {MaxWorkers: 100},
	//	},
	//	Workers: workers,
	//})
	riverClient, err := river.NewClient(riverpgxv5.New(dbPool), &river.Config{
		// 空的設定，只用於發送任務
	})

	if err != nil {
		panic(err)
	}

	f, err := riverClient.Insert(ctx,
		worker.RefundArgs{PlayerNo: 1, GameNo: 2, ShouldCancel: true},
		&river.InsertOpts{
			//ScheduledAt: time.Now().Add(5 * time.Minute),
			ScheduledAt: time.Now().Add(3 * time.Second),
		})
	if err != nil {
		panic(err)
	}
	fmt.Println(f)

	var isCancelled = false
	if isCancelled {
		if _, err = riverClient.JobCancel(ctx, f.Job.ID); err != nil {
			panic(err)
		}
	}

	if err := riverClient.Stop(ctx); err != nil {
		panic(err)
	}

}
