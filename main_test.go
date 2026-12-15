package main

import (
	"os"
	"testing"
	"time"
)

func TestWaitForShutdownStepCompletes(t *testing.T) {
	done := make(chan struct{})
	close(done)

	result, sig := waitForShutdownStep(done, make(chan os.Signal), time.Second)
	if result != shutdownCompleted || sig != nil {
		t.Fatalf("waitForShutdownStep() = (%v, %v), want completed", result, sig)
	}
}

func TestWaitForShutdownStepTimesOut(t *testing.T) {
	result, sig := waitForShutdownStep(make(chan struct{}), make(chan os.Signal), time.Millisecond)
	if result != shutdownTimedOut || sig != nil {
		t.Fatalf("waitForShutdownStep() = (%v, %v), want timed out", result, sig)
	}
}

func TestWaitForShutdownStepDetectsSecondInterrupt(t *testing.T) {
	interrupts := make(chan os.Signal, 1)
	interrupts <- os.Interrupt

	result, sig := waitForShutdownStep(make(chan struct{}), interrupts, time.Second)
	if result != shutdownInterrupted || sig != os.Interrupt {
		t.Fatalf("waitForShutdownStep() = (%v, %v), want interrupted by %v", result, sig, os.Interrupt)
	}
}
