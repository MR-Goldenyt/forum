package helpers

import (
	"database/sql"
	"log"
	"sync"
	"time"
)

var SessionTimers = make(map[string]*time.Timer)
var TimersLock sync.Mutex

func StartSessionCleanup(db *sql.DB) {
	// Run immediately on start
	cleanSessions(db)
	ticker := time.NewTicker(30 * time.Minute)
	go func() {

		// Then run on every tick
		for range ticker.C {
			cleanSessions(db)
		}
	}()
}

func cleanSessions(db *sql.DB) {
	// Use UTC to match your DB storage
	nowUTC := time.Now().UTC()

	res, err := db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, nowUTC)
	if err != nil {
		log.Printf("error cleaning sessions: %v", err)
		return
	}

	rows, _ := res.RowsAffected()
	log.Printf("✅ Cleaned %d expired session(s)", rows)
}

func StartAutoLogout(sessionToken string, userID int, db *sql.DB) {
	TimersLock.Lock()
	// Stop existing timer if any
	if t, ok := SessionTimers[sessionToken]; ok {
		t.Stop()
	}

	// Create new timer
	timer := time.AfterFunc(30*time.Second, func() {
		_, err := db.Exec(`DELETE FROM sessions WHERE id = ?`, sessionToken)
		if err != nil {
			log.Printf("Failed auto-logout user=%d: %v", userID, err)
		}
		TimersLock.Lock()
		delete(SessionTimers, sessionToken)
		TimersLock.Unlock()
	})

	SessionTimers[sessionToken] = timer
	TimersLock.Unlock()
}	
