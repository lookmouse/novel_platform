package model

// BookSnapshot 用于生成审核任务的 new_content/pre_content JSON
// 注意：这里的 json tag 要和前端约定的 snake_case 一致
type BookSnapshot struct {
	BookName string `json:"book_name"`
	CoverURI string `json:"cover_uri"`
	Category int32  `json:"category"`
	Intro    string `json:"intro"`
}

type VolumeSnapshot struct {
	VolumeName string `json:"volume_name"`
}
type ChapterSnapshot struct {
	ChapterName    string `json:"chapter_name"`
	ChapterContent string `json:"chapter_content"`
	WordCount      int64  `json:"word_count"`
}
