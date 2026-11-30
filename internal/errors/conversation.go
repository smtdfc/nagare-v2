package apperrors

var (
	ErrMessageNotFound   = NewError("Message not found", 404)
	ErrAddMessagesFailed = NewError("Cannot add messages to the session at this time", 400)
	ErrGetHistoryFailed  = NewError("Cannot get the conversation history at this time", 400)
)
