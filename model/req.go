package model

type InfoReq struct {
	FilePath string `json:"file_path" form:"file_path" binding:"required"`
}

type MsgDataReq struct {
	FilePath  string   `json:"file_path" form:"file_path" binding:"required"`
	Topics    []string `json:"topics" form:"topics"`
	StartTime int64    `json:"start_time" form:"start_time"`
	EndTime   int64    `json:"end_time" form:"end_time"`
}
