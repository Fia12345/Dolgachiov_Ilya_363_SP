package main

import (
 "database/sql"
 "io/ioutil" // Добавьте этот импорт
 "log/slog"
 "net/http"
 "os"

 "library-api/internal/handler"
 "library-api/internal/repository"

 _ "modernc.org/sqlite"
)
func main() {
 logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

 db, err := sql.Open("sqlite", "./library.db")
 if err != nil {
  logger.Error("failed to connect to db", "error", err)
  os.Exit(1)
 }
 defer db.Close()

 initSQL, err := ioutil.ReadFile("migrations/init.sql")
 if err == nil {
  _, err = db.Exec(string(initSQL))
  if err != nil {
   logger.Error("failed to execute init.sql", "error", err)
  }
 }
 repo := repository.New(db)
 h := &handler.Handler{Repo: repo}
 http.HandleFunc("/books", h.CreateBook)
 logger.Info("Server starting on :8080")
 http.ListenAndServe(":8080", nil)
}