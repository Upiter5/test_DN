package model

type User struct {
    ID       int64  `json:"id"`
    Username string `json:"username"`
    Points   int    `json:"points"`
    Referrer *int64 `json:"referrer"`
}
