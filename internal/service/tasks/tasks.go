package tasks

type Task interface {
	Handle() (int, error)
	//markAs
	ReturnStatus() string
}
