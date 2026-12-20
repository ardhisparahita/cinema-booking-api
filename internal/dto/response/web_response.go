package response

const (
	StatusSuccess = "Success"
	StatusError   = "Error"
)

type WebResponse struct {
	Code    int    `json:"code"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}
