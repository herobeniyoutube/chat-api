package models

type ChatCreateRequestDto struct {
	Title string `json:"title"`
}
type ChatCreateResponseDto struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}
