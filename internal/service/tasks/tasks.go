package tasks

type Task interface {
	Handle() (int, error)
	MarkAs(string)
	ReturnStatus() string
}
