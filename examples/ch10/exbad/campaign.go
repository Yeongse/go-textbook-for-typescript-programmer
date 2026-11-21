package exbad

import (
	"database/sql"
	"os"
	"time"
)

func IsCampaignOpen() bool {
	db, _ := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	var endsAt time.Time
	db.QueryRow("SELECT ends_at FROM campaigns LIMIT 1").Scan(&endsAt)
	return time.Now().Before(endsAt)
}
