package tasks

type Task interface {
	Handle() (int, error)
}
