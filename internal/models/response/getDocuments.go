package response

type DocumentData struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type DocumentChunkData struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Text      string `json:"text"`
	PageCount int32  `json:"pageCount"`
}
