package main

import (
	"context"
	"fmt"
	"time"
)

func runScheduler(ctx context.Context) {
	for {
		next := nextMinute(time.Now())
		timer := time.NewTimer(time.Until(next))

		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		if !isOnTime(time.Now(), next) {
			continue
		}
		if err := ringTimebellIfScheduled(next); err != nil {
			fmt.Println("Failed to ring timebell:", err)
		}
	}
}

func nextMinute(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute()+1, 0, 0, now.Location())
}

func isOnTime(now time.Time, target time.Time) bool {
	return !now.Before(target) && now.Sub(target) <= time.Minute
}
