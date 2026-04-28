package models

type BodyNote struct {
    ID      string `json:"id"`
    Content string `json:"content"`
}

type GetRequest struct {
    ID string `json:"id"`
}

type CreateRequest struct {
    Content string `json:"content"`
}

type DeleteRequest struct {
    ID string `json:"id"`
}

type UpdateRequest struct {
    Content string `json:"content"`
}