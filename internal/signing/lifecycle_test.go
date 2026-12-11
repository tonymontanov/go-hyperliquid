package signing

import (
	"runtime"
	"testing"
	"time"
)

func TestCloseWaitsForSigningKey(t *testing.T) {

	var signer, err = NewSigner(testPrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	signer.mu.RLock()
	var done chan struct{} = make(chan struct{})
	go func() { signer.Close(); close(done) }()
	var deadline time.Time = time.Now().Add(time.Second)
	for signer.mu.TryRLock() {
		signer.mu.RUnlock()
		if time.Now().After(deadline) {
			signer.mu.RUnlock()
			t.Fatal("Close did not request key lock")
		}
		runtime.Gosched()
	}
	select {
	case <-done:
		t.Fatal("key cleared while reader holds it")
	default:
	}
	signer.mu.RUnlock()
	<-done
	_, err = signer.SignDigest(&[32]byte{})
	if err != ErrSignerDisabled {
		t.Fatalf("sign after Close: %v", err)
	}
}

func TestConcurrentSignAndClose(t *testing.T) {
	var s, err = NewSigner(testPrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	var ready chan struct{} = make(chan struct{})
	var done chan struct{} = make(chan struct{})
	go func() {
		defer close(done)
		close(ready)
		for {
			var err error
			_, err = s.SignDigest(&[32]byte{})
			if err == ErrSignerDisabled {
				return
			}
			if err != nil {
				t.Errorf("sign: %v", err)
				return
			}
		}
	}()
	<-ready
	s.Close()
	<-done
}
