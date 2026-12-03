package toolkit

type CoreError struct {
	Message string
	Err     error
}

func (e *CoreError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}
