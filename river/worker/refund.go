package worker

import (
	"github.com/riverqueue/river"
)

type RefundArgs struct {
	PlayerNo     int  `json:"PlayerNo"`
	GameNo       int  `json:"GameNo"`
	ShouldCancel bool `json:"ShouldCancel"`
}

func (RefundArgs) Kind() string { return "refund" }

type RefundWorker struct {
	river.WorkerDefaults[RefundArgs]
}

//func (w *RefundWorker) Work(ctx context.Context, job *river.Job[RefundArgs]) error {
//	fmt.Println(job.Args.PlayerNo)
//	fmt.Println(job.Args.GameNo)
//	return nil
//}
