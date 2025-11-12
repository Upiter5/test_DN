package model

type Task struct {
    ID     int64  `json:"id"`
    Name   string `json:"name"`
    Reward int    `json:"reward"`
}
