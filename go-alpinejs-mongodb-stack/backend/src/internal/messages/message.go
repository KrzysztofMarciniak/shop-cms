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

	MessageMethodNotAllowed  Message = "method not allowed"
	MessageInvalidJSON       Message = "invalid JSON"
	MessageInvalidInput      Message = "invalid input"
	MessageInvalidEmail      Message = "invalid email"
	MessageWeakPassword      Message = "password too weak"
	MessageServerError       Message = "server error"
	MessageDuplicateEmail    Message = "email already registered"
	MessageRegisterSuccess   Message = "registration successful"
	MessageStatusOK          Message = "ok"
)
