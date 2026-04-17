package model

type CalcRequest struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
}

type CalcResponse struct {
	Result float64 `json:"result"`
}
