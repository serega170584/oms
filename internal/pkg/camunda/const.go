package camunda

type (
	MessageType string
	TaskType    string
	Process     string
	OrderType   string
	ErrorCode   string
)

func (ec ErrorCode) String() string {
	return string(ec)
}

func (tt TaskType) String() string {
	return string(tt)
}

func (pr Process) PointerString() *string {
	return typeToPointerType(string(pr))
}

func (pr Process) String() string {
	return string(pr)
}

func typeToPointerType[T any](v T) *T {
	return &v
}
