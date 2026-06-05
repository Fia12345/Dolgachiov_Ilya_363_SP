package models

import "time"

type Book struct {
    ID     string json:"id"
    Title  string json:"title"
    Author string json:"author"
    ISBN   string json:"isbn"
    Year   int    json:"year"
    Status string json:"status" // Available / Issued
}

[span_1](start_span)// Добавьте сюда структуры User и Issue согласно ТЗ[span_1](end_span)