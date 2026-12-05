package main

import (
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitForClockWhenNoMinimumIsConfigured(t *testing.T) {
	if !waitForClock(0, nil) {
		t.Fatal("an unset minimum must not delay startup")
	}
}

func TestWaitForClockContinuesAtMinimum(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		minimum := time.Now().Add(3 * time.Second)
		completed := make(chan bool, 1)
		go func() { completed <- waitForClock(minimum.Unix(), nil) }()

		time.Sleep(2 * time.Second)
		synctest.Wait()
		select {
		case <-completed:
			t.Fatal("startup continued before the minimum time")
		default:
		}

		time.Sleep(time.Second)
		synctest.Wait()
		select {
		case started := <-completed:
			if !started {
				t.Fatal("startup should continue when the clock reaches the minimum")
			}
		default:
			t.Fatal("startup remained blocked after the clock reached the minimum")
		}
	})
}

func TestWaitForClockCanBeStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stop := make(chan os.Signal, 1)
		completed := make(chan bool, 1)
		go func() { completed <- waitForClock(time.Now().Add(time.Hour).Unix(), stop) }()
		synctest.Wait()
		stop <- os.Interrupt
		synctest.Wait()
		select {
		case started := <-completed:
			if started {
				t.Fatal("an interrupted startup must not continue")
			}
		default:
			t.Fatal("startup did not respond to its shutdown signal")
		}
	})
}
