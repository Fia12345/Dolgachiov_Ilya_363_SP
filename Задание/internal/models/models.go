package models

import "time"

type Book struct {
    ID     string json:"id"
    Title  string json:"title"
    Author string json:"author"
    ISBN   string json:"isbn"
    Year   int    json:"year"
    Status string json:"status" 
}

[span_1](start_span)
