package bookoverflow_test

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/deployagram/deployagram-go/gotest"
	kafkastack "github.com/deployagram/deployagram-go/kafka-stack"
)

// TestMain starts the Collector, then the Kafka broker and Schema Registry, and points the Collector at them.
func TestMain(m *testing.M) {
	options := kafkastack.EnvironmentOptions()
	options.NoProxy = true
	os.Exit(gotest.MainWith(m, options, kafkastack.BeforeRun))
}

// kafkaBrokers returns the broker that BeforeRun started for the run.
func kafkaBrokers() []string {
	return []string{kafkastack.Current().Bootstrap}
}

// randomSuffix returns eight random hex characters, so each test's topic is its own.
func randomSuffix(t interface{ Fatal(...any) }) string {
	raw := make([]byte, 4)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(raw)
}
