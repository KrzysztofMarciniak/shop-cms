package messages

type Status string

const (
	StatusOK           Status = "ok"
	StatusError        Status = "error"
	StatusUnknown      Status = "unknown"
	StatusUnauthorized Status = "unauthorized"
	StatusForbidden    Status = "forbidden"
	StatusNotFound     Status = "notfound"
)
