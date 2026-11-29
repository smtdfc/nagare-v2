package conversation

type Worker struct{}

func (w *Worker) Do() {

}

// @Injectable
func NewWorker() *Worker {
	return &Worker{}
}
