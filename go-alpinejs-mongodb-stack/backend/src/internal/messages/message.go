package messages

type Message string

const (
	MessageConnected          Message = "connected"
	MessageConnectionError    Message = "connection error"
	MessageConfigFailed       Message = "configuration failed"
	MessageUnauthorized       Message = "unauthorized access"
	MessageForbidden          Message = "forbidden"
	MessageNotFound           Message = "resource not found"
	MessageInternalServerError Message = "internal server error"
)
